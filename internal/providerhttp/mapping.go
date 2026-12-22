package providerhttp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
)

func requestPayload(operation providerconfig.Operation, source any)(any,error) {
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

func responsePayload(operation providerconfig.Operation, raw []byte, collection bool)([]byte,error) {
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
		return json.Marshal(map[string]any{"offers":mapped})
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
		object,ok:=current.(map[string]any); if !ok{return nil,false}
		current,ok=object[part]; if !ok{return nil,false}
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
