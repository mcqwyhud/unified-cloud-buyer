package providerconfig

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"path"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const MaxConfigBytes = 1 << 20

var (
	idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	operationPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
)

type Duration time.Duration

func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode { return errors.New("duration must be a string") }
	parsed, err := time.ParseDuration(node.Value)
	if err != nil { return err }
	*d = Duration(parsed)
	return nil
}

type Config struct {
	ProviderDir string `yaml:"-"`
	SchemaVersion string `yaml:"schema_version"`
	Provider Provider `yaml:"provider"`
	API API `yaml:"api"`
	AuthProfiles map[string]Auth `yaml:"auth_profiles,omitempty"`
	Operations map[string]Operation `yaml:"operations"`
}

type Provider struct {
	ID string `yaml:"id"`
	Name string `yaml:"name"`
	Categories []string `yaml:"categories,omitempty"`
	MaxQuantity int `yaml:"max_quantity,omitempty"`
}

type API struct {
	BaseURL string `yaml:"base_url"`
	DefaultBaseURL string `yaml:"-"`
	AllowedHosts []string `yaml:"allowed_hosts"`
	Timeout Duration `yaml:"timeout"`
}

type Auth struct {
	Type string `yaml:"type"`
	CredentialRef string `yaml:"credential_ref"`
	KeyLocation string `yaml:"key_location,omitempty"`
	KeyName string `yaml:"key_name,omitempty"`
	Token string `yaml:"-" json:"-"`
	APIKey string `yaml:"-" json:"-"`
	Username string `yaml:"-" json:"-"`
	Password string `yaml:"-" json:"-"`
	AccessKeyID string `yaml:"-" json:"-"`
	AccessKeySecret string `yaml:"-" json:"-"`
	Headers map[string]string `yaml:"-" json:"-"`
}

type Credential struct {
	Token string `yaml:"token,omitempty"`
	APIKey string `yaml:"api_key,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	AccessKeyID string `yaml:"access_key_id,omitempty"`
	AccessKeySecret string `yaml:"access_key_secret,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty"`
}

type CredentialsFile struct {
	SchemaVersion string `yaml:"schema_version"`
	Providers map[string]map[string]Credential `yaml:"providers"`
	APIOverrides map[string]string `yaml:"api_overrides,omitempty"`
}

type ResponseCondition struct { Path string `yaml:"path"`; Equals string `yaml:"equals"` }

type Enrichment struct {
	Method string `yaml:"method"`
	Path string `yaml:"path"`
	RPCAction string `yaml:"rpc_action,omitempty"`
	RPCVersion string `yaml:"rpc_version,omitempty"`
	AuthProfile string `yaml:"auth_profile,omitempty"`
	QueryMapping map[string]string `yaml:"query_mapping"`
	QueryTemplates map[string]string `yaml:"query_templates,omitempty"`
	ResponseCollectionPath string `yaml:"response_collection_path"`
	ResponseItemMapping map[string]string `yaml:"response_item_mapping"`
	TargetPath string `yaml:"target_path"`
}

// OfferEnrichment performs an additional read request and merges mapped values
// into each discovered offer. Mapping source paths may contain offer placeholders.
type OfferEnrichment struct {
	Method string `yaml:"method"`
	Path string `yaml:"path"`
	AuthProfile string `yaml:"auth_profile,omitempty"`
	QueryTemplates map[string]string `yaml:"query_templates,omitempty"`
	ResponseMapping map[string]string `yaml:"response_mapping"`
	ResponseDefaults map[string]any `yaml:"response_defaults,omitempty"`
}

type Operation struct {
	Effect string `yaml:"effect"`
	InputSchema map[string]any `yaml:"input_schema,omitempty"`
	Method string `yaml:"method"`
	Path string `yaml:"path"`
	PathParameters map[string]string `yaml:"path_parameters,omitempty"`
	HeaderMapping map[string]string `yaml:"header_mapping,omitempty"`
	Timeout Duration `yaml:"timeout,omitempty"`
	AuthProfile string `yaml:"auth_profile,omitempty"`
	RPCAction string `yaml:"rpc_action,omitempty"`
	RPCVersion string `yaml:"rpc_version,omitempty"`
	SuccessStatus []int `yaml:"success_status,omitempty"`
	DefinitiveFailureStatus []int `yaml:"definitive_failure_status,omitempty"`
	SuccessResponse *ResponseCondition `yaml:"success_response,omitempty"`
	MaxResponseBytes int64 `yaml:"max_response_bytes,omitempty"`
	RequestFormat string `yaml:"request_format,omitempty"`
	ResponseFormat string `yaml:"response_format,omitempty"`
	XMLRoot string `yaml:"xml_root,omitempty"`
	QueryParameter string `yaml:"query_parameter,omitempty"`
	QueryMapping map[string]string `yaml:"query_mapping,omitempty"`
	RequestMapping map[string]string `yaml:"request_mapping,omitempty"`
	OptionalRequestMapping map[string]string `yaml:"optional_request_mapping,omitempty"`
	BodyFile string `yaml:"body_file,omitempty"`
	ResponseMapping map[string]string `yaml:"response_mapping,omitempty"`
	ResponseDefaults map[string]any `yaml:"response_defaults,omitempty"`
	ResponseCollectionPath string `yaml:"response_collection_path,omitempty"`
	ResponseCollectionName string `yaml:"response_collection_name,omitempty"`
	ResponseItemMapping map[string]string `yaml:"response_item_mapping,omitempty"`
	ResponseItemDefaults map[string]any `yaml:"response_item_defaults,omitempty"`
	ResponseResourcesPath string `yaml:"response_resources_path,omitempty"`
	ResponseResourceMapping map[string]string `yaml:"response_resource_mapping,omitempty"`
	ResponseResourceDefaults map[string]any `yaml:"response_resource_defaults,omitempty"`
	Enrichments []Enrichment `yaml:"enrichments,omitempty"`
	OfferEnrichments []OfferEnrichment `yaml:"offer_enrichments,omitempty"`
	AllowedQueryParameters []string `yaml:"-"`
}

func LoadFile(filename string) (Config,error) {
	f,err:=os.Open(filename); if err!=nil{return Config{},err}; defer f.Close()
	return Load(f)
}

func Load(reader io.Reader) (Config,error) {
	data,err:=io.ReadAll(io.LimitReader(reader,MaxConfigBytes+1)); if err!=nil{return Config{},err}
	if len(data)>MaxConfigBytes{return Config{},errors.New("provider config exceeds 1 MiB")}
	decoder:=yaml.NewDecoder(strings.NewReader(string(data))); decoder.KnownFields(true)
	var cfg Config
	if err:=decoder.Decode(&cfg); err!=nil{return Config{},fmt.Errorf("decode provider config: %w",err)}
	var extra any
	if err:=decoder.Decode(&extra); err!=io.EOF { if err==nil{return Config{},errors.New("provider config must contain exactly one YAML document")}; return Config{},fmt.Errorf("decode trailing YAML document: %w",err) }
	if err:=cfg.Validate(); err!=nil{return Config{},err}
	return cfg,nil
}

func (c Config) Validate() error {
	if c.SchemaVersion!="1" { return fmt.Errorf("unsupported schema_version %q",c.SchemaVersion) }
	if !idPattern.MatchString(c.Provider.ID) { return errors.New("provider.id must be a lowercase slug") }
	if strings.TrimSpace(c.Provider.Name)=="" { return errors.New("provider.name is required") }
	if c.Provider.MaxQuantity<0 { return errors.New("provider.max_quantity must not be negative") }
	seenCategories:=map[string]struct{}{}
	for _,category:=range c.Provider.Categories { if strings.TrimSpace(category)=="" { return errors.New("provider.categories must not contain empty values") }; if _,exists:=seenCategories[category]; exists { return fmt.Errorf("duplicate provider category %q",category) }; seenCategories[category]=struct{}{} }
	if time.Duration(c.API.Timeout)<=0 || time.Duration(c.API.Timeout)>2*time.Minute { return errors.New("api.timeout must be between 1ns and 2m") }
	base,err:=url.Parse(c.API.BaseURL)
	if err!=nil || base.Host=="" || base.User!=nil || base.RawQuery!="" || base.Fragment!="" { return errors.New("api.base_url must be an absolute URL without credentials, query, or fragment") }
	if base.Scheme!="https" && !(base.Scheme=="http" && isLoopbackHost(base.Hostname())) { return errors.New("api.base_url must use HTTPS (HTTP is allowed only for loopback testing)") }
	allowed:=make(map[string]struct{},len(c.API.AllowedHosts))
	for _,host:=range c.API.AllowedHosts {
		host=strings.ToLower(strings.TrimSpace(host))
		if host=="" || strings.ContainsAny(host,"/:@") { return fmt.Errorf("invalid allowed host %q",host) }
		allowed[host]=struct{}{}
	}
	if _,ok:=allowed[strings.ToLower(base.Hostname())]; !ok { return errors.New("api.base_url host must appear in api.allowed_hosts") }
	for name,auth:=range c.AuthProfiles {
		if !idPattern.MatchString(name) { return fmt.Errorf("invalid auth profile name %q",name) }
		if strings.TrimSpace(auth.CredentialRef)=="" { return fmt.Errorf("auth profile %q: credential_ref is required",name) }
		switch auth.Type {
		case "bearer":
		case "api_key":
			if strings.TrimSpace(auth.KeyName)=="" { return fmt.Errorf("auth profile %q: key_name is required",name) }
			if auth.KeyLocation!="header" && auth.KeyLocation!="query" && auth.KeyLocation!="form" { return fmt.Errorf("auth profile %q: key_location must be header, query, or form",name) }
			if auth.KeyLocation=="header" && !validHeaderName(auth.KeyName) { return fmt.Errorf("auth profile %q: invalid API key header name",name) }
			if auth.KeyLocation!="header" && !validParameterName(auth.KeyName) { return fmt.Errorf("auth profile %q: invalid API key parameter name",name) }
		case "basic":
		case "alibaba_rpc":
		case "headers":
		default:
			return fmt.Errorf("auth profile %q: unsupported auth type %q",name,auth.Type)
		}
	}
	
	for name,op:=range c.Operations {
		if op.InputSchema != nil { if err := ValidateInputSchemaDefinition(op.InputSchema); err != nil { return fmt.Errorf("operation %s input_schema: %w", name, err) } }
		if !operationPattern.MatchString(name) { return fmt.Errorf("invalid operation name %q",name) }
		if op.Effect!="read" && op.Effect!="write" && op.Effect!="destructive" { return fmt.Errorf("operation %s: invalid effect",name) }
		method:=strings.ToUpper(op.Method)
		if method!=op.Method { return fmt.Errorf("operation %s: method must be uppercase",name) }
		switch op.Effect {
		case "read": if method!="GET" && method!="POST" { return fmt.Errorf("operation %s: read requires GET or POST",name) }
		case "write": if method!="POST" && method!="PUT" && method!="PATCH" { return fmt.Errorf("operation %s: write requires POST, PUT, or PATCH",name) }
		case "destructive": if method!="DELETE" && method!="POST" { return fmt.Errorf("operation %s: destructive requires DELETE or POST",name) }
		}
		if err:=validatePath(op.Path); err!=nil { return fmt.Errorf("operation %s: %w",name,err) }
		if op.BodyFile!="" { clean:=filepath.Clean(op.BodyFile); if filepath.IsAbs(clean) || clean=="." || clean==".." || strings.HasPrefix(clean,".."+string(filepath.Separator)) { return fmt.Errorf("operation %s: body_file must stay inside provider directory",name) } }
		if err:=validatePathParameters(op.Path, op.PathParameters); err!=nil { return fmt.Errorf("operation %s: %w",name,err) }
		for header,source:=range op.HeaderMapping { if !validHeaderName(header) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid header_mapping",name) } }
		if op.Timeout<0 || time.Duration(op.Timeout)>time.Duration(c.API.Timeout) { return fmt.Errorf("operation %s: timeout exceeds API timeout",name) }
		if op.MaxResponseBytes<0 || op.MaxResponseBytes>16<<20 { return fmt.Errorf("operation %s: max_response_bytes must be <= 16 MiB",name) }
		if op.AuthProfile!="" { if _,ok:=c.AuthProfiles[op.AuthProfile]; !ok { return fmt.Errorf("operation %s: unknown auth_profile",name) } }
		if op.RequestFormat!="" && op.RequestFormat!="json" && op.RequestFormat!="form" && op.RequestFormat!="xml" { return fmt.Errorf("operation %s: unsupported request_format",name) }
		if op.ResponseFormat!="" && op.ResponseFormat!="json" && op.ResponseFormat!="xml" { return fmt.Errorf("operation %s: unsupported response_format",name) }
		if op.XMLRoot!="" && !validXMLRoot(op.XMLRoot) { return fmt.Errorf("operation %s: invalid xml_root",name) }
		if op.XMLRoot!="" && op.RequestFormat!="xml" { return fmt.Errorf("operation %s: xml_root requires request_format xml",name) }
		if op.QueryParameter!="" && (op.Effect!="read" || strings.TrimSpace(op.QueryParameter)!=op.QueryParameter) { return fmt.Errorf("operation %s: query_parameter is allowed only for read operations",name) }
		if op.QueryParameter!="" && len(op.QueryMapping)>0 { return fmt.Errorf("operation %s: use query_parameter or query_mapping, not both",name) }
		if len(op.QueryMapping)>0 && (len(op.RequestMapping)>0 || len(op.OptionalRequestMapping)>0) { return fmt.Errorf("operation %s: use query_mapping or request body mappings, not both",name) }
		if op.ResponseCollectionPath!="" && len(op.ResponseMapping)>0 { return fmt.Errorf("operation %s: use response_mapping or response_collection_path, not both",name) }
		if op.ResponseResourcesPath!="" && op.Effect!="write" { return fmt.Errorf("operation %s: response_resources_path is only allowed for write operations",name) }
		if op.ResponseResourcesPath!="" && !validFieldPath(op.ResponseResourcesPath) { return fmt.Errorf("operation %s: invalid response_resources_path",name) }
		if op.ResponseResourcesPath!="" && len(op.ResponseResourceMapping)==0 { return fmt.Errorf("operation %s: response_resources_path requires response_resource_mapping",name) }
		if op.ResponseResourcesPath!="" && op.ResponseResourceMapping["id"]=="" { return fmt.Errorf("operation %s: response_resource_mapping must map resource id",name) }
		if op.ResponseResourcesPath=="" && (len(op.ResponseResourceMapping)>0 || len(op.ResponseResourceDefaults)>0) { return fmt.Errorf("operation %s: response resource mappings require response_resources_path",name) }
		if op.ResponseCollectionPath!="" && op.Effect!="read" { return fmt.Errorf("operation %s: response collections are only allowed for read operations",name) }
		for _,parameter:=range op.AllowedQueryParameters { if !validParameterName(parameter) { return fmt.Errorf("operation %s: invalid allowed query parameter",name) } }
		for target,source:=range op.QueryMapping { if !validParameterName(target) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid query_mapping",name) } }
		for target,source:=range op.RequestMapping { if !validFieldPath(target) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid request_mapping path",name) } }
		for target,source:=range op.OptionalRequestMapping { if !validFieldPath(target) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid optional_request_mapping path",name) }; if _,exists:=op.RequestMapping[target]; exists { return fmt.Errorf("operation %s: request mapping target %q is both required and optional",name,target) } }
		for target,source:=range op.ResponseMapping { if !validFieldPath(target) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid response_mapping path",name) } }
		for target:=range op.ResponseDefaults { if !validFieldPath(target) { return fmt.Errorf("operation %s: invalid response_defaults path",name) } }
		for target,source:=range op.ResponseItemMapping { if !validFieldPath(target) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid response_item_mapping path",name) } }
		for target:=range op.ResponseItemDefaults { if !validFieldPath(target) { return fmt.Errorf("operation %s: invalid response_item_defaults path",name) } }
		for target,source:=range op.ResponseResourceMapping { if !validFieldPath(target) || !validFieldPath(source) { return fmt.Errorf("operation %s: invalid response_resource_mapping path",name) } }
		for target:=range op.ResponseResourceDefaults { if !validFieldPath(target) { return fmt.Errorf("operation %s: invalid response_resource_defaults path",name) } }
		if len(op.OfferEnrichments)>0 && name!="discover" { return fmt.Errorf("operation %s: offer_enrichments are only allowed for discover",name) }
		for i,enrichment:=range op.OfferEnrichments {
			prefix:=fmt.Sprintf("operation %s offer_enrichment %d",name,i)
			if enrichment.Method!="GET" && enrichment.Method!="POST" { return fmt.Errorf("%s: method must be GET or POST",prefix) }
			if err:=validatePath(enrichment.Path); err!=nil { return fmt.Errorf("%s: %w",prefix,err) }
			if enrichment.AuthProfile!="" { if _,ok:=c.AuthProfiles[enrichment.AuthProfile]; !ok { return fmt.Errorf("%s: unknown auth_profile",prefix) } }
			if len(enrichment.ResponseMapping)==0 { return fmt.Errorf("%s: response_mapping is required",prefix) }
			for key:=range enrichment.QueryTemplates { if !validParameterName(key) { return fmt.Errorf("%s: invalid query_templates key",prefix) } }
			for target:=range enrichment.ResponseMapping {
				if !validFieldPath(target) || !(strings.HasPrefix(target,"attributes.") || strings.HasPrefix(target,"price.")) { return fmt.Errorf("%s: response_mapping targets must be under attributes or price",prefix) }
			}
			for target:=range enrichment.ResponseDefaults {
				if !validFieldPath(target) || !(strings.HasPrefix(target,"attributes.") || strings.HasPrefix(target,"price.")) { return fmt.Errorf("%s: response_defaults targets must be under attributes or price",prefix) }
			}
		}
		if len(op.Enrichments)>0 && name!="resource_get" { return fmt.Errorf("operation %s: enrichments are only allowed for resource_get",name) }
		for i,enrichment:=range op.Enrichments {
			prefix:=fmt.Sprintf("operation %s enrichment %d",name,i)
			if enrichment.Method!="GET" && enrichment.Method!="POST" { return fmt.Errorf("%s: method must be GET or POST",prefix) }
			if err:=validatePath(enrichment.Path); err!=nil { return fmt.Errorf("%s: %w",prefix,err) }
			if enrichment.AuthProfile!="" { if _,ok:=c.AuthProfiles[enrichment.AuthProfile]; !ok { return fmt.Errorf("%s: unknown auth_profile",prefix) } }
			if enrichment.AuthProfile=="" && op.AuthProfile!="" && c.AuthProfiles[op.AuthProfile].Type=="alibaba_rpc" && (enrichment.RPCAction=="" || enrichment.RPCVersion=="") { return fmt.Errorf("%s: Alibaba RPC requires rpc_action and rpc_version",prefix) }
			if enrichment.AuthProfile!="" && c.AuthProfiles[enrichment.AuthProfile].Type=="alibaba_rpc" && (enrichment.RPCAction=="" || enrichment.RPCVersion=="") { return fmt.Errorf("%s: Alibaba RPC requires rpc_action and rpc_version",prefix) }
			if enrichment.AuthProfile!="" && c.AuthProfiles[enrichment.AuthProfile].Type!="alibaba_rpc" && (enrichment.RPCAction!="" || enrichment.RPCVersion!="") { return fmt.Errorf("%s: RPC fields require alibaba_rpc auth",prefix) }
			if !validFieldPath(enrichment.ResponseCollectionPath) || len(enrichment.ResponseItemMapping)==0 || !validFieldPath(enrichment.TargetPath) { return fmt.Errorf("%s: response collection, item mapping, and target_path are required",prefix) }
			if _,ok:=enrichment.ResponseItemMapping["id"]; !ok { return fmt.Errorf("%s: response_item_mapping must map id",prefix) }
			for key,path:=range enrichment.QueryMapping { if !validParameterName(key) || !validFieldPath(path) { return fmt.Errorf("%s: invalid query_mapping",prefix) } }
			for key:=range enrichment.QueryTemplates { if !validParameterName(key) { return fmt.Errorf("%s: invalid query_templates key",prefix) }; if _,exists:=enrichment.QueryMapping[key]; exists { return fmt.Errorf("%s: query parameter %q is mapped twice",prefix,key) } }
			for target,path:=range enrichment.ResponseItemMapping { if !validFieldPath(target) || !validFieldPath(path) { return fmt.Errorf("%s: invalid response_item_mapping",prefix) } }
		}
		if op.SuccessResponse!=nil && (!validFieldPath(op.SuccessResponse.Path) || strings.TrimSpace(op.SuccessResponse.Equals)=="") { return fmt.Errorf("operation %s: success_response requires a valid path and non-empty equals",name) }
		if op.SuccessResponse!=nil && op.ResponseFormat!="" && op.ResponseFormat!="json" { return fmt.Errorf("operation %s: success_response requires JSON responses",name) }
		if op.ResponseCollectionPath!="" && (!validFieldPath(op.ResponseCollectionPath) || len(op.ResponseItemMapping)==0) { return fmt.Errorf("operation %s: response_collection_path requires a valid response_item_mapping",name) }
		if op.ResponseCollectionPath=="" && (len(op.ResponseItemMapping)>0 || op.ResponseCollectionName!="") { return fmt.Errorf("operation %s: response collection settings require response_collection_path",name) }
		if op.ResponseCollectionName!="" && !validFieldPath(op.ResponseCollectionName) { return fmt.Errorf("operation %s: invalid response_collection_name",name) }
		if op.AuthProfile!="" {
			auth:=c.AuthProfiles[op.AuthProfile]
			if auth.Type=="alibaba_rpc" {
				if op.RPCAction=="" || op.RPCVersion=="" { return fmt.Errorf("operation %s: alibaba_rpc requires rpc_action and rpc_version",name) }
				if op.Method!="GET" && op.RequestFormat!="form" { return fmt.Errorf("operation %s: alibaba_rpc write operations require request_format form",name) }
				if op.RequestFormat!="" && op.RequestFormat!="form" { return fmt.Errorf("operation %s: alibaba_rpc only supports form requests",name) }
			} else if op.RPCAction!="" || op.RPCVersion!="" { return fmt.Errorf("operation %s: rpc_action and rpc_version require alibaba_rpc auth",name) }
			if auth.Type=="api_key" && auth.KeyLocation=="form" && (op.RequestFormat!="form" || op.Effect=="read") { return fmt.Errorf("operation %s: form API key requires a non-read operation with request_format form",name) }
			if auth.Type=="api_key" && auth.KeyLocation=="header" { for header:=range op.HeaderMapping { if strings.EqualFold(header,auth.KeyName) { return fmt.Errorf("operation %s: API key header conflicts with header_mapping",name) } } }
			if auth.Type=="api_key" && auth.KeyLocation=="query" { if _,exists:=op.QueryMapping[auth.KeyName]; exists { return fmt.Errorf("operation %s: API key query parameter conflicts with query_mapping",name) } }
		}
		seen:=map[int]struct{}{}
		for _,status:=range op.SuccessStatus { if status<200 || status>299 { return fmt.Errorf("operation %s: invalid success status",name) }; seen[status]=struct{}{} }
		for _,status:=range op.DefinitiveFailureStatus { if status<400 || status>499 { return fmt.Errorf("operation %s: definitive failure status must be 4xx",name) }; if _,ok:=seen[status]; ok { return fmt.Errorf("operation %s: status appears in multiple classes",name) }; seen[status]=struct{}{} }
	}
	return nil
}

func validatePath(value string) error {
	if !strings.HasPrefix(value,"/") || strings.HasPrefix(value,"//") || strings.ContainsAny(value,"\\?#") { return errors.New("path must be a safe absolute path relative to the API base URL") }
	for _,segment:=range strings.Split(value,"/") { if segment=="." || segment==".." { return errors.New("path traversal is not allowed") } }
	decoded,err:=url.PathUnescape(value)
	if err!=nil || strings.Contains(decoded,"\\") { return errors.New("invalid encoded path") }
	for _,segment:=range strings.Split(decoded,"/") { if segment=="." || segment==".." { return errors.New("encoded path traversal is not allowed") } }
	if path.Clean(value)!=value { return errors.New("path must be normalized") }
	return nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host,"localhost") { return true }
	ip:=net.ParseIP(host)
	return ip!=nil && ip.IsLoopback()
}

func validFieldPath(value string) bool {
	if value=="" || strings.HasPrefix(value,".") || strings.HasSuffix(value,".") || strings.Contains(value,"..") { return false }
	for _,r:=range value { if !(r>='a'&&r<='z') && !(r>='A'&&r<='Z') && !(r>='0'&&r<='9') && r!='_' && r!='-' && r!='.' { return false } }
	return true
}

func validatePathParameters(pathValue string, mappings map[string]string) error {
	used := map[string]struct{}{}
	for i := 0; i < len(pathValue); {
		if pathValue[i] == '}' { return errors.New("unmatched path parameter closing brace") }
		if pathValue[i] != '{' { i++; continue }
		end := strings.IndexByte(pathValue[i+1:], '}')
		if end < 0 { return errors.New("unterminated path parameter") }
		end += i + 1
		name := pathValue[i+1:end]
		if !validPathParameterName(name) { return fmt.Errorf("invalid path parameter name %q", name) }
		if _, ok := mappings[name]; !ok { return fmt.Errorf("path parameter %q has no path_parameters mapping", name) }
		used[name] = struct{}{}
		i = end + 1
	}
	for name, source := range mappings {
		if !validPathParameterName(name) || !validFieldPath(source) { return fmt.Errorf("invalid path_parameters mapping %q", name) }
		if _, ok := used[name]; !ok { return fmt.Errorf("path_parameters mapping %q is not used by path", name) }
	}
	return nil
}

func validPathParameterName(value string) bool {
	if value == "" || !((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z') || value[0] == '_') { return false }
	for _, r := range value[1:] { if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && r != '_' { return false } }
	return true
}

func validParameterName(value string) bool {
	if strings.TrimSpace(value)=="" || strings.ContainsAny(value,"&=?#\r\n") { return false }
	return true
}

func validHeaderName(value string) bool {
	if value=="" { return false }
	switch strings.ToLower(value) {
	case "host", "content-length", "transfer-encoding", "connection", "proxy-authorization", "proxy-authenticate", "trailer", "te", "upgrade", "authorization", "accept", "content-type", "cookie", "set-cookie":
		return false
	}
	for _,r:=range value { if !(r>='a'&&r<='z') && !(r>='A'&&r<='Z') && !(r>='0'&&r<='9') && !strings.ContainsRune("!#$%&'*+-.^_`|~",r) { return false } }
	return true
}

func validXMLRoot(value string) bool {
	if value=="" { return false }
	for i,r:=range value { if !(r=='_' || r>='A'&&r<='Z' || r>='a'&&r<='z' || i>0&&(r>='0'&&r<='9'||r=='-'||r=='.')) { return false } }
	return true
}
