package providerhttp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

func requestPayloadWithConfig(config providerconfig.Config, operation providerconfig.Operation, source any)(any,error) {
    if operation.BodyFile != "" {
        if config.ProviderDir == "" { return nil, errors.New("provider directory is unavailable for body template") }
        filename := filepath.Join(config.ProviderDir, filepath.Clean(operation.BodyFile))
        raw, err := os.ReadFile(filename)
        if err != nil { return nil, fmt.Errorf("read request body template: %w", err) }
        var template any
        if err := json.Unmarshal(raw, &template); err != nil { return nil, fmt.Errorf("decode request body template %s: %w", operation.BodyFile, err) }
        encoded, err := json.Marshal(source); if err != nil { return nil, err }
        var decoded any
        if err := json.Unmarshal(encoded, &decoded); err != nil { return nil, err }
        return renderTemplateValue(template, decoded, false)
    }
	if len(operation.RequestMapping)==0 && len(operation.OptionalRequestMapping)==0 { return source,nil }
	var decoded any
	encoded,err:=json.Marshal(source); if err!=nil{return nil,err}
	if err=json.Unmarshal(encoded,&decoded); err!=nil{return nil,err}
	result:=map[string]any{}
	for target,path:=range operation.RequestMapping {
		value,ok:=getPath(decoded,path); if !ok { return nil,fmt.Errorf("request mapping source %q is missing",path) }
		if err:=setPath(result,target,value); err!=nil{return nil,err}
	}
	for target,path:=range operation.OptionalRequestMapping {
		value,ok:=getPath(decoded,path); if !ok { continue }
		if err:=setPath(result,target,value); err!=nil{return nil,err}
	}
	return result,nil
}


func requestPayload(operation providerconfig.Operation, source any) (any, error) { return requestPayloadWithConfig(providerconfig.Config{}, operation, source) }


var placeholderPattern = regexp.MustCompile("^\\{\\{([a-zA-Z0-9_.-]+)(\\?)?\\}\\}$")
var embeddedPlaceholderPattern = regexp.MustCompile("\\{\\{([a-zA-Z0-9_.-]+)\\}\\}")

// renderTemplateValue resolves JSON placeholders without evaluating code.
func renderTemplateValue(value any, source any, inArray bool) (any, error) {
    switch typed := value.(type) {
    case string:
        if match := placeholderPattern.FindStringSubmatch(typed); match != nil {
            resolved, ok := getPath(source, match[1])
            if !ok {
                if match[2] == "?" && !inArray { return nil, nil }
                return nil, fmt.Errorf("request template value %q is missing", match[1])
            }
            return resolved, nil
        }
        unresolved := false
        result := embeddedPlaceholderPattern.ReplaceAllStringFunc(typed, func(token string) string {
            match := embeddedPlaceholderPattern.FindStringSubmatch(token)
            resolved, ok := getPath(source, match[1])
            if !ok { unresolved = true; return token }
            if text, ok := resolved.(string); ok { return text }
            encoded, _ := json.Marshal(resolved)
            return string(encoded)
        })
        if unresolved { return nil, fmt.Errorf("request template contains an unresolved placeholder: %s", result) }
        return result, nil
    case map[string]any:
        output := make(map[string]any, len(typed))
        for key, child := range typed {
            rendered, err := renderTemplateValue(child, source, false)
            if err != nil { return nil, fmt.Errorf("template field %s: %w", key, err) }
            if rendered == nil {
                if text, ok := child.(string); ok { if match := placeholderPattern.FindStringSubmatch(text); match != nil && match[2] == "?" { continue } }
            }
            output[key] = rendered
        }
        return output, nil
    case []any:
        output := make([]any, 0, len(typed))
        for _, child := range typed {
            rendered, err := renderTemplateValue(child, source, true)
            if err != nil { return nil, err }
            if rendered == nil { return nil, errors.New("optional placeholders are not allowed in arrays") }
            output = append(output, rendered)
        }
        return output, nil
    default:
        return value, nil
    }
}

func responsePayload(operation providerconfig.Operation, raw []byte, collection bool)([]byte,error) {
	if operation.ResponseResourcesPath!="" {
		var decoded any
		if err:=json.Unmarshal(raw,&decoded); err!=nil{return nil,err}
		itemsValue,ok:=getPath(decoded,operation.ResponseResourcesPath)
		if !ok{return nil,fmt.Errorf("response resources path %q is missing",operation.ResponseResourcesPath)}
		items,ok:=itemsValue.([]any)
		if !ok{return nil,errors.New("response resources path is not an array")}
		resources:=make([]any,0,len(items))
		for _,item:=range items {
			entry,err:=mapFields(item,operation.ResponseResourceMapping); if err!=nil{return nil,err}
			for target,defaultValue:=range operation.ResponseResourceDefaults { if _,exists:=getPath(entry,target); !exists { if err:=setPath(entry,target,defaultValue); err!=nil{return nil,err} } }
			resources=append(resources,entry)
		}
		result:=map[string]any{}
		if len(operation.ResponseMapping)>0 { mapped,err:=mapFields(decoded,operation.ResponseMapping); if err!=nil{return nil,err}; result=mapped }
		result["resources"]=resources
		for target,defaultValue:=range operation.ResponseDefaults { if _,exists:=getPath(result,target); !exists { if err:=setPath(result,target,defaultValue); err!=nil{return nil,err} } }
		return json.Marshal(result)
	}
	if operation.ResponseCollectionPath!="" {
		var decoded any
		if err:=json.Unmarshal(raw,&decoded); err!=nil{return nil,err}
		value,ok:=getPath(decoded,operation.ResponseCollectionPath); if !ok{return nil,fmt.Errorf("response collection path %q is missing",operation.ResponseCollectionPath)}
		items,ok:=value.([]any); if !ok{return nil,errors.New("response collection path is not an array")}
		mapped:=make([]any,0,len(items))
		for _,item:=range items {
			entry,err:=mapFields(item,operation.ResponseItemMapping); if err!=nil{return nil,err}
			for target,defaultValue:=range operation.ResponseItemDefaults {
				if _,exists:=getPath(entry,target); !exists {
					if err:=setPath(entry,target,defaultValue); err!=nil{return nil,err}
				}
			}
			mapped=append(mapped,entry)
		}
		collectionName:=operation.ResponseCollectionName
		if collectionName=="" { collectionName="offers" }
		return json.Marshal(map[string]any{collectionName:mapped})
	}
	if len(operation.ResponseMapping)==0 { return raw,nil }
	var decoded any
	if err:=json.Unmarshal(raw,&decoded); err!=nil{return nil,err}
	mapped,err:=mapFields(decoded,operation.ResponseMapping); if err!=nil{return nil,err}
	for target,defaultValue:=range operation.ResponseDefaults {
		if _,exists:=getPath(mapped,target); !exists { if err:=setPath(mapped,target,defaultValue); err!=nil{return nil,err} }
	}
	return json.Marshal(mapped)
}

func mapFields(source any,mapping map[string]string)(map[string]any,error) {
	result:=map[string]any{}
	for target,path:=range mapping {
		value,ok:=getPath(source,path); if !ok{return nil,fmt.Errorf("response mapping source %q is missing",path)}
		if err:=setPath(result,target,value); err!=nil{return nil,err}
	}
	return result,nil
}

func getPath(source any,path string)(any,bool) {
	current:=source
	for _,part:=range strings.Split(path,".") {
		switch typed := current.(type) {
		case map[string]any:
			value,ok:=typed[part]; if !ok{return nil,false}; current=value
		case []any:
			index,err:=strconv.Atoi(part); if err!=nil || index<0 || index>=len(typed){return nil,false}; current=typed[index]
		default:
			return nil,false
		}
	}
	return current,true
}

func setPath(target map[string]any,path string,value any)error {
	parts:=strings.Split(path,".")
	current:=target
	for _,part:=range parts[:len(parts)-1] {
		next,ok:=current[part].(map[string]any)
		if !ok { next=map[string]any{}; current[part]=next }
		current=next
	}
	current[parts[len(parts)-1]]=value
	return nil
}

func normalizeResponse(operation providerconfig.Operation,raw []byte,collection bool)([]byte,error) {
	mapped,err:=responsePayload(operation,bytes.TrimSpace(raw),collection)
	if err!=nil{return nil,err}
	if !json.Valid(mapped){return nil,errors.New("mapped provider response is not valid JSON")}
	return mapped,nil
}

func queryParameters(operation providerconfig.Operation, source any)(map[string]string,error) {
	if len(operation.QueryMapping)==0 { return nil,nil }
	encoded,err:=json.Marshal(source); if err!=nil{return nil,err}
	var decoded any
	if err:=json.Unmarshal(encoded,&decoded); err!=nil{return nil,err}
	values:=make(map[string]string,len(operation.QueryMapping))
	for name,path:=range operation.QueryMapping {
		value,ok:=getPath(decoded,path); if !ok{return nil,fmt.Errorf("query mapping source %q is missing",path)}
		switch typed:=value.(type) {
		case string: values[name]=typed
		case bool: values[name]=strconv.FormatBool(typed)
		case float64: values[name]=strconv.FormatFloat(typed,'f',-1,64)
		default: raw,err:=json.Marshal(typed); if err!=nil{return nil,err}; values[name]=string(raw)
		}
	}
	return values,nil
}

func pathParameters(operation providerconfig.Operation, source any) (map[string]string, error) {
	return mappedStringParameters(operation.PathParameters, source, "path")
}

func headerParameters(operation providerconfig.Operation, source any) (map[string]string, error) {
	return mappedStringParameters(operation.HeaderMapping, source, "header")
}

func mappedStringParameters(mapping map[string]string, source any, kind string) (map[string]string, error) {
	if len(mapping) == 0 { return nil, nil }
	encoded, err := json.Marshal(source)
	if err != nil { return nil, err }
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil { return nil, err }
	values := make(map[string]string, len(mapping))
	for name, path := range mapping {
		value, ok := getPath(decoded, path)
		if !ok { return nil, fmt.Errorf("%s mapping source %q is missing", kind, path) }
		switch typed := value.(type) {
		case string: values[name] = typed
		case bool: values[name] = strconv.FormatBool(typed)
		case float64: values[name] = strconv.FormatFloat(typed, 'f', -1, 64)
		default:
			raw, err := json.Marshal(typed)
			if err != nil { return nil, err }
			values[name] = string(raw)
		}
	}
	return values, nil
}
