package providerhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
	"github.com/mcqwyhud/unified-service-tool/internal/catalog"
	"github.com/mcqwyhud/unified-service-tool/internal/providerruntime"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
)

// Provider maps configured HTTP operations to the shared purchase and resource
// lifecycle contracts. Vendor-specific differences are expressed as safe YAML
// field mappings; no provider-specific Go implementation is required.
type Provider struct {
	config providerconfig.Config
	runtime *providerruntime.Runtime
	registry *catalog.Registry
}

type Options struct { Registry *catalog.Registry }

func New(config providerconfig.Config, runtime *providerruntime.Runtime, options ...Options) (*Provider,error) {
	if err:=config.Validate(); err!=nil { return nil,err }
	if runtime==nil { runtime=providerruntime.New(nil) }
	provider:=&Provider{config:config,runtime:runtime}
	if len(options)>0 { provider.registry=options[0].Registry }
	return provider,nil
}
func (p *Provider) ID() string { return p.config.Provider.ID }

// WorkflowSchema returns the declared input contract for a configured operation.
// A JSON null result means the provider has no declared schema (legacy workflow).
func (p *Provider) WorkflowSchema(operationName string) (json.RawMessage, error) {
	operation, ok := p.config.Operations[operationName]
	if !ok { return nil, fmt.Errorf("provider %s does not define workflow %q", p.ID(), operationName) }
	if operation.InputSchema == nil { return json.RawMessage("null"), nil }
	encoded, err := json.Marshal(operation.InputSchema)
	if err != nil { return nil, fmt.Errorf("encode workflow input schema: %w", err) }
	return json.RawMessage(encoded), nil
}

func (p *Provider) Discover(ctx context.Context,request purchase.Request)([]purchase.Offer,error) {
	if p.config.Provider.MaxQuantity>0 && request.Quantity>p.config.Provider.MaxQuantity { return nil,fmt.Errorf("provider %s supports at most %d item(s) per purchase",p.ID(),p.config.Provider.MaxQuantity) }
	if len(p.config.Provider.Categories)>0 {
		allowed:=false
		for _,category:=range p.config.Provider.Categories { if category==request.Category { allowed=true; break } }
		if !allowed { return nil,nil }
	}
	if _,ok:=p.config.Operations["discover"]; !ok { return nil,errors.New("provider does not define discover operation") }
	operation:=p.config.Operations["discover"]
	source:=map[string]any{"request":request}
	query,err:=queryParameters(operation,source); if err!=nil{return nil,err}
	pathValues,err:=pathParameters(operation,source); if err!=nil{return nil,err}
	headers,err:=headerParameters(operation,source); if err!=nil{return nil,err}
	var payload any
	if operation.QueryParameter!="" || operation.BodyFile!="" { payload,err=requestPayloadWithConfig(p.config,operation,source); if err!=nil{return nil,err} }
	response,err:=p.runtime.DoWithOptions(ctx,p.config,"discover",payload,providerruntime.RequestOptions{Query:query,Path:pathValues,Headers:headers})
	if err!=nil { return nil,err }
	body,err:=normalizeResponse(operation,response.Body,true); if err!=nil{return nil,err}
	var result struct { Offers []purchase.Offer `json:"offers"` }
	if err:=json.Unmarshal(body,&result); err!=nil { return nil,fmt.Errorf("decode normalized offers: %w",err) }
	if len(operation.OfferEnrichments)>0 {
		for i,enrichment:=range operation.OfferEnrichments {
			source:=map[string]any{"request":request}
			templateSource,sourceErr:=normalizeTemplateSource(source)
			if sourceErr!=nil { return nil,fmt.Errorf("normalize discover enrichment template source: %w",sourceErr) }
			query:=make(map[string]string,len(enrichment.QueryTemplates))
			for key,template:=range enrichment.QueryTemplates {
				rendered,renderErr:=renderTemplateValue(template,templateSource,false)
				if renderErr!=nil { return nil,fmt.Errorf("discover offer enrichment %d query %s: %w",i,key,renderErr) }
				value,ok:=rendered.(string); if !ok { return nil,fmt.Errorf("discover offer enrichment %d query %s must render to a string",i,key) }
				query[key]=value
			}
			name:=fmt.Sprintf("discover_offer_enrichment_%d",i)
			enrichmentOperation:=providerconfig.Operation{Effect:"read",Method:enrichment.Method,Path:enrichment.Path,AuthProfile:enrichment.AuthProfile,MaxResponseBytes:operation.MaxResponseBytes,Timeout:operation.Timeout}
			for key:=range enrichment.QueryTemplates { enrichmentOperation.AllowedQueryParameters=append(enrichmentOperation.AllowedQueryParameters,key) }
			if enrichmentOperation.AuthProfile=="" { enrichmentOperation.AuthProfile=operation.AuthProfile }
			cfg:=p.config
			cfg.Operations=make(map[string]providerconfig.Operation,len(p.config.Operations)+1)
			for key,value:=range p.config.Operations { cfg.Operations[key]=value }
			cfg.Operations[name]=enrichmentOperation
			response,responseErr:=p.runtime.DoWithOptions(ctx,cfg,name,nil,providerruntime.RequestOptions{Query:query})
			if responseErr!=nil { return nil,fmt.Errorf("discover offer enrichment %d: %w",i,responseErr) }
			var decoded any
			decoder:=json.NewDecoder(bytes.NewReader(response.Body))
			decoder.UseNumber()
			if decodeErr:=decoder.Decode(&decoded); decodeErr!=nil { return nil,fmt.Errorf("decode discover offer enrichment %d: %w",i,decodeErr) }
			for j:=range result.Offers {
				offer:=result.Offers[j]
				merged,matched,mergeErr:=mergeOfferEnrichment(offer,decoded,request,enrichment)
				if mergeErr!=nil { return nil,fmt.Errorf("discover offer enrichment %d offer %s: %w",i,offer.ID,mergeErr) }
				if matched { result.Offers[j]=merged }
			}
		}
	}
	offers:=make([]purchase.Offer,0,len(result.Offers))
	for i:=range result.Offers {
		offer:=result.Offers[i]
		if offer.ProviderID=="" { offer.ProviderID=p.ID() }
		if request.CapabilityID!="" {
			if p.registry==nil { return nil,errors.New("capability registry is not configured") }
			attributes:=make(map[string]any,len(offer.Attributes))
			for key,raw:=range offer.Attributes {
				var value any
				if err:=json.Unmarshal(raw,&value); err!=nil { return nil,fmt.Errorf("offer %s attribute %s: %w",offer.ID,key,err) }
				attributes[key]=value
			}
			if err:=p.registry.Validate(request.CapabilityID,request.CapabilityVersion,attributes); err!=nil {
				return nil,fmt.Errorf("offer %s capability validation: %w",offer.ID,err)
			}
		}
		matches,matchErr:=matchesRequirements(offer.Attributes,request.Requirements)
		if matchErr!=nil{return nil,matchErr}
		if !matches { continue }
		offers=append(offers,offer)
	}
	return offers,nil
}

func (p *Provider) Purchase(ctx context.Context,request purchase.Request,offer purchase.Offer)(purchase.Order,error) {
	if _,ok:=p.config.Operations["purchase"]; !ok { return purchase.Order{},errors.New("provider does not define purchase operation") }
	operation:=p.config.Operations["purchase"]
	source:=map[string]any{"request":request,"offer":offer}
	payload,err:=requestPayloadWithConfig(p.config,operation,source)
	if err!=nil{return purchase.Order{},err}
	pathValues,err:=pathParameters(operation,source); if err!=nil{return purchase.Order{},err}
	headers,err:=headerParameters(operation,source); if err!=nil{return purchase.Order{},err}
	response,err:=p.runtime.DoWithOptions(ctx,p.config,"purchase",payload,providerruntime.RequestOptions{Path:pathValues,Headers:headers})
	if err!=nil { if errors.Is(err,providerruntime.ErrDefinitiveRejection) { return purchase.Order{},fmt.Errorf("%w: %v",purchase.ErrProviderRejected,err) }; return purchase.Order{},err }
	body,err:=normalizeResponse(operation,response.Body,false); if err!=nil{return purchase.Order{},fmt.Errorf("%w: map order response: %v",providerruntime.ErrResultUnknown,err)}
	var order purchase.Order
	if err:=json.Unmarshal(body,&order); err!=nil { return purchase.Order{},fmt.Errorf("%w: decode normalized order: %v",providerruntime.ErrResultUnknown,err) }
	if order.ProviderID=="" { order.ProviderID=p.ID() }
	for i:=range order.Resources {
		if order.Resources[i].ProviderID=="" { order.Resources[i].ProviderID=p.ID() }
		if order.Resources[i].Category=="" { order.Resources[i].Category=request.Category }
	}
	return order,nil
}

// CallWorkflow executes a configured read workflow without adding a provider-specific Go method.
func (p *Provider) CallWorkflow(ctx context.Context, operationName string, input json.RawMessage) (json.RawMessage, error) {
	if operationName == "resource_get" {
		return nil, fmt.Errorf("operation %q uses a dedicated business tool", operationName)
	}
	operation, ok := p.config.Operations[operationName]
	if !ok {
		return nil, fmt.Errorf("provider %s does not define workflow %q", p.ID(), operationName)
	}
	if operation.Effect != "read" {
		return nil, fmt.Errorf("generic workflow calls only allow read operations; %q has effect %q", operationName, operation.Effect)
	}
	var inputValue any = map[string]any{}
	if len(input) > 0 && string(input) != "null" {
		if err := json.Unmarshal(input, &inputValue); err != nil {
			return nil, fmt.Errorf("decode workflow input: %w", err)
		}
	}
	if err := providerconfig.ValidateInput(operation.InputSchema, inputValue); err != nil {
		return nil, fmt.Errorf("validate workflow %s input: %w", operationName, err)
	}
	// Read-only discover is also exposed here for administrator catalog synchronization.
	// The same parameters object is available as both request.parameters (discover templates)
	// and input.parameters (other read workflows); purchase/discovery selection remains unchanged.
	source := map[string]any{"input": inputValue, "request": inputValue}
	query, err := queryParameters(operation, source)
	if err != nil { return nil, err }
	pathValues, err := pathParameters(operation, source)
	if err != nil { return nil, err }
	headers, err := headerParameters(operation, source)
	if err != nil { return nil, err }
	var payload any
	if operation.QueryParameter != "" || operation.BodyFile != "" || len(operation.RequestMapping) > 0 || len(operation.OptionalRequestMapping) > 0 {
		payload, err = requestPayloadWithConfig(p.config, operation, source)
		if err != nil { return nil, err }
	}
	response, err := p.runtime.DoWithOptions(ctx, p.config, operationName, payload, providerruntime.RequestOptions{Query: query, Path: pathValues, Headers: headers})
	if err != nil { return nil, err }
	body, err := normalizeResponse(operation, response.Body, true)
	if err != nil { return nil, fmt.Errorf("map workflow %s response: %w", operationName, err) }
	return json.RawMessage(body), nil
}

// ValidateWorkflow checks a configured write operation and renders its request locally
// without sending an HTTP request. It runs before the idempotency record is submitted.
func (p *Provider) ValidateWorkflow(operationName string, input json.RawMessage) error {
	if operationName == "purchase" || operationName == "renew" || operationName == "release" || operationName == "resource_get" {
		return fmt.Errorf("operation %q uses a dedicated business tool", operationName)
	}
	operation, ok := p.config.Operations[operationName]
	if !ok { return fmt.Errorf("provider %s does not define workflow %q", p.ID(), operationName) }
	if operation.Effect != "write" {
		return fmt.Errorf("generic workflow execution only allows effect write; %q has effect %q", operationName, operation.Effect)
	}
	var inputValue any = map[string]any{}
	if len(input) > 0 && string(input) != "null" {
		if err := json.Unmarshal(input, &inputValue); err != nil { return fmt.Errorf("decode workflow input: %w", err) }
	}
	source := map[string]any{"input": inputValue, "request": inputValue}
	if _, err := queryParameters(operation, source); err != nil { return err }
	if _, err := pathParameters(operation, source); err != nil { return err }
	if _, err := headerParameters(operation, source); err != nil { return err }
	if operation.BodyFile != "" || len(operation.RequestMapping) > 0 || len(operation.OptionalRequestMapping) > 0 {
		if _, err := requestPayloadWithConfig(p.config, operation, source); err != nil { return err }
	}
	return nil
}

// ExecuteWorkflow executes a configured, non-destructive write operation.
// It deliberately does not execute "destructive" workflows; those remain behind
// dedicated lifecycle tools with resource identity checks.
func (p *Provider) ExecuteWorkflow(ctx context.Context, operationName string, input json.RawMessage) (json.RawMessage, error) {
	if operationName == "purchase" || operationName == "renew" || operationName == "release" || operationName == "resource_get" {
		return nil, fmt.Errorf("operation %q uses a dedicated business tool", operationName)
	}
	operation, ok := p.config.Operations[operationName]
	if !ok { return nil, fmt.Errorf("provider %s does not define workflow %q", p.ID(), operationName) }
	if operation.Effect != "write" {
		return nil, fmt.Errorf("generic workflow execution only allows effect write; %q has effect %q", operationName, operation.Effect)
	}
	var inputValue any = map[string]any{}
	if len(input) > 0 && string(input) != "null" {
		if err := json.Unmarshal(input, &inputValue); err != nil { return nil, fmt.Errorf("decode workflow input: %w", err) }
	}
	source := map[string]any{"input": inputValue, "request": inputValue}
	query, err := queryParameters(operation, source)
	if err != nil { return nil, err }
	pathValues, err := pathParameters(operation, source)
	if err != nil { return nil, err }
	headers, err := headerParameters(operation, source)
	if err != nil { return nil, err }
	var payload any
	if operation.BodyFile != "" || len(operation.RequestMapping) > 0 || len(operation.OptionalRequestMapping) > 0 {
		payload, err = requestPayloadWithConfig(p.config, operation, source)
		if err != nil { return nil, err }
	}
	response, err := p.runtime.DoWithOptions(ctx, p.config, operationName, payload, providerruntime.RequestOptions{Query: query, Path: pathValues, Headers: headers})
	if err != nil {
		if errors.Is(err, providerruntime.ErrDefinitiveRejection) {
			return nil, fmt.Errorf("%w: %v", purchase.ErrProviderRejected, err)
		}
		return nil, err
	}
	body, err := normalizeResponse(operation, response.Body, false)
	if err != nil { return nil, fmt.Errorf("%w: map workflow %s response: %v", providerruntime.ErrResultUnknown, operationName, err) }
	return json.RawMessage(body), nil
}

func (p *Provider) GetResource(ctx context.Context,resourceID string)(purchase.Resource,error) {
	if _,ok:=p.config.Operations["resource_get"]; !ok { return purchase.Resource{},errors.New("provider does not define resource_get operation") }
	operation:=p.config.Operations["resource_get"]
	source:=map[string]any{"resource_id":resourceID}
	query,err:=queryParameters(operation,source); if err!=nil{return purchase.Resource{},err}
	pathValues,err:=pathParameters(operation,source); if err!=nil{return purchase.Resource{},err}
	headers,err:=headerParameters(operation,source); if err!=nil{return purchase.Resource{},err}
	var payload any
	if operation.QueryParameter!="" || operation.BodyFile!="" { payload,err=requestPayloadWithConfig(p.config,operation,source); if err!=nil{return purchase.Resource{},err} }
	response,err:=p.runtime.DoWithOptions(ctx,p.config,"resource_get",payload,providerruntime.RequestOptions{Query:query,Path:pathValues,Headers:headers})
	if err!=nil { return purchase.Resource{},err }
	body,err:=normalizeResponse(operation,response.Body,false); if err!=nil{return purchase.Resource{},err}
	var resource purchase.Resource
	if err:=json.Unmarshal(bytes.TrimSpace(body),&resource); err!=nil { return purchase.Resource{},fmt.Errorf("decode normalized resource: %w",err) }
	if resource.ProviderID=="" { resource.ProviderID=p.ID() }
	if len(operation.Enrichments)>0 {
		encoded,marshalErr:=json.Marshal(resource); if marshalErr!=nil { return purchase.Resource{},marshalErr }
		var resourceData map[string]any
		if unmarshalErr:=json.Unmarshal(encoded,&resourceData); unmarshalErr!=nil { return purchase.Resource{},unmarshalErr }
		source:=map[string]any{"resource_id":resourceID,"resource":resourceData}
		for i,enrichment:=range operation.Enrichments {
			name:=fmt.Sprintf("resource_get_enrichment_%d",i)
			enrichmentOperation:=providerconfig.Operation{Effect:"read",Method:enrichment.Method,Path:enrichment.Path,AuthProfile:enrichment.AuthProfile,QueryMapping:enrichment.QueryMapping,ResponseCollectionPath:enrichment.ResponseCollectionPath,ResponseItemMapping:enrichment.ResponseItemMapping,MaxResponseBytes:operation.MaxResponseBytes,Timeout:operation.Timeout}
			for key := range enrichment.QueryTemplates { enrichmentOperation.AllowedQueryParameters = append(enrichmentOperation.AllowedQueryParameters, key) }
			if enrichmentOperation.AuthProfile=="" { enrichmentOperation.AuthProfile=operation.AuthProfile }
			enrichmentOperation.RPCAction=enrichment.RPCAction
			enrichmentOperation.RPCVersion=enrichment.RPCVersion
			if enrichmentOperation.RPCAction=="" { enrichmentOperation.RPCAction=operation.RPCAction }
			if enrichmentOperation.RPCVersion=="" { enrichmentOperation.RPCVersion=operation.RPCVersion }
			cfg:=p.config
			cfg.Operations=make(map[string]providerconfig.Operation,len(p.config.Operations)+1)
			for key,value:=range p.config.Operations { cfg.Operations[key]=value }
			cfg.Operations[name]=enrichmentOperation
			query,queryErr:=queryParameters(enrichmentOperation,source); if queryErr!=nil { return purchase.Resource{},fmt.Errorf("resource enrichment %d query: %w",i,queryErr) }
			for key,template:=range enrichment.QueryTemplates { value,renderErr:=renderTemplateValue(template,source,false); if renderErr!=nil { return purchase.Resource{},fmt.Errorf("resource enrichment %d query template %s: %w",i,key,renderErr) }; textValue,ok:=value.(string); if !ok { return purchase.Resource{},fmt.Errorf("resource enrichment %d query template %s must render to a string",i,key) }; query[key]=textValue }
			response,responseErr:=p.runtime.DoWithOptions(ctx,cfg,name,nil,providerruntime.RequestOptions{Query:query})
			if responseErr!=nil { return purchase.Resource{},fmt.Errorf("resource enrichment %d: %w",i,responseErr) }
			mapped,mapErr:=normalizeResponse(enrichmentOperation,response.Body,true); if mapErr!=nil { return purchase.Resource{},fmt.Errorf("resource enrichment %d mapping: %w",i,mapErr) }
			var collection struct { Offers []any `json:"offers"` }
			if decodeErr:=json.Unmarshal(mapped,&collection); decodeErr!=nil { return purchase.Resource{},decodeErr }
			if err:=setPath(resourceData,enrichment.TargetPath,collection.Offers); err!=nil { return purchase.Resource{},err }
			source["resource"]=resourceData
		}
		encoded,marshalErr=json.Marshal(resourceData); if marshalErr!=nil { return purchase.Resource{},marshalErr }
		if decodeErr:=json.Unmarshal(encoded,&resource); decodeErr!=nil { return purchase.Resource{},decodeErr }
	}
	return resource,nil
}

func (p *Provider) Renew(ctx context.Context,request purchase.RenewalRequest,resource purchase.Resource)(purchase.Renewal,error) {
	if _,ok:=p.config.Operations["renew"]; !ok { return purchase.Renewal{},errors.New("provider does not define renew operation") }
	operation:=p.config.Operations["renew"]
	source:=map[string]any{"request":request,"resource":resource}
	payload,err:=requestPayloadWithConfig(p.config,operation,source)
	if err!=nil{return purchase.Renewal{},err}
	pathValues,err:=pathParameters(operation,source); if err!=nil{return purchase.Renewal{},err}
	headers,err:=headerParameters(operation,source); if err!=nil{return purchase.Renewal{},err}
	response,err:=p.runtime.DoWithOptions(ctx,p.config,"renew",payload,providerruntime.RequestOptions{Path:pathValues,Headers:headers})
	if err!=nil { if errors.Is(err,providerruntime.ErrDefinitiveRejection) { return purchase.Renewal{},fmt.Errorf("%w: %v",purchase.ErrProviderRejected,err) }; return purchase.Renewal{},err }
	body,err:=normalizeResponse(operation,response.Body,false); if err!=nil{return purchase.Renewal{},fmt.Errorf("%w: map renewal response: %v",providerruntime.ErrResultUnknown,err)}
	var renewal purchase.Renewal
	if err:=json.Unmarshal(body,&renewal); err!=nil { return purchase.Renewal{},fmt.Errorf("%w: decode normalized renewal: %v",providerruntime.ErrResultUnknown,err) }
	if renewal.ProviderID=="" { renewal.ProviderID=p.ID() }
	return renewal,nil
}


func normalizeTemplateSource(source any) (any,error) {
	encoded,err:=json.Marshal(source)
	if err!=nil { return nil,err }
	decoder:=json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var decoded any
	if err:=decoder.Decode(&decoded); err!=nil { return nil,err }
	return decoded,nil
}

// mergeOfferEnrichment applies a configured mapping to one offer. If any mapped
// source is absent, the enrichment is skipped for that offer rather than
// producing a partial object (for example, a currency without an amount).
func mergeOfferEnrichment(offer purchase.Offer,response any,request purchase.Request,enrichment providerconfig.OfferEnrichment)(purchase.Offer,bool,error) {
	source:=map[string]any{"response":response,"offer":offer,"request":request}
	templateSource,err:=normalizeTemplateSource(source)
	if err!=nil { return offer,false,err }
	mapped:=map[string]any{}
	for target,pathTemplate:=range enrichment.ResponseMapping {
		rendered,err:=renderTemplateValue(pathTemplate,templateSource,false)
		if err!=nil { return offer,false,err }
		path,ok:=rendered.(string); if !ok { return offer,false,fmt.Errorf("response mapping %s must resolve to a string path",target) }
		value,exists:=getPath(templateSource,path)
		if !exists { return offer,false,nil }
		if err:=setPath(mapped,target,value); err!=nil { return offer,false,err }
	}
	for target,defaultValue:=range enrichment.ResponseDefaults {
		if _,exists:=getPath(mapped,target); !exists {
			if err:=setPath(mapped,target,defaultValue); err!=nil { return offer,false,err }
		}
	}
	encoded,err:=json.Marshal(offer); if err!=nil { return offer,false,err }
	var offerData map[string]any
	if err:=json.Unmarshal(encoded,&offerData); err!=nil { return offer,false,err }
	for target,value:=range mapped {
		if err:=setPath(offerData,target,value); err!=nil { return offer,false,err }
	}
	encoded,err=json.Marshal(offerData); if err!=nil { return offer,false,err }
	var merged purchase.Offer
	if err:=json.Unmarshal(encoded,&merged); err!=nil { return offer,false,err }
	return merged,true,nil
}

func matchesRequirements(attributes map[string]json.RawMessage,requirements map[string]json.RawMessage)(bool,error) {
	for key,raw:=range requirements {
		var wanted any
		if err:=json.Unmarshal(raw,&wanted); err!=nil{return false,err}
		gotRaw,ok:=attributes[key]
		if !ok{return false,nil}
		var got any
		if err:=json.Unmarshal(gotRaw,&got); err!=nil{return false,err}
		if reflect.DeepEqual(wanted,got){continue}
		if values,ok:=got.([]any); ok {
			found:=false
			for _,value:=range values { if reflect.DeepEqual(wanted,value){found=true;break} }
			if found {continue}
		}
		return false,nil
	}
	return true,nil
}
