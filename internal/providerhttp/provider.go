package providerhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerruntime"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/purchase"
)

// Provider is the normalized HTTP adapter contract. A provider workflow must
// expose canonical Offer, Order, and Resource JSON until a richer mapping DSL
// is introduced; vendor-specific responses must not be guessed.
type Provider struct {
	config providerconfig.Config
	runtime *providerruntime.Runtime
}

func New(config providerconfig.Config, runtime *providerruntime.Runtime) (*Provider,error) {
	if err:=config.Validate(); err!=nil { return nil,err }
	if runtime==nil { runtime=providerruntime.New(nil) }
	return &Provider{config:config,runtime:runtime},nil
}
func (p *Provider) ID() string { return p.config.Provider.ID }

func (p *Provider) Discover(ctx context.Context,request purchase.Request)([]purchase.Offer,error) {
	if _,ok:=p.config.Operations["discover"]; !ok { return nil,errors.New("provider does not define discover operation") }
	response,err:=p.runtime.Do(ctx,p.config,"discover",request)
	if err!=nil { return nil,err }
	var result struct { Offers []purchase.Offer `json:"offers"` }
	if err:=json.Unmarshal(response.Body,&result); err!=nil { return nil,fmt.Errorf("decode normalized offers: %w",err) }
	for i:=range result.Offers {
		if result.Offers[i].ProviderID=="" { result.Offers[i].ProviderID=p.ID() }
	}
	return result.Offers,nil
}

func (p *Provider) Purchase(ctx context.Context,request purchase.Request,offer purchase.Offer)(purchase.Order,error) {
	if _,ok:=p.config.Operations["purchase"]; !ok { return purchase.Order{},errors.New("provider does not define purchase operation") }
	response,err:=p.runtime.Do(ctx,p.config,"purchase",map[string]any{"request":request,"offer":offer})
	if err!=nil { return purchase.Order{},err }
	var order purchase.Order
	if err:=json.Unmarshal(response.Body,&order); err!=nil { return purchase.Order{},fmt.Errorf("%w: decode normalized order: %v",providerruntime.ErrResultUnknown,err) }
	if order.ProviderID=="" { order.ProviderID=p.ID() }
	return order,nil
}

func (p *Provider) GetResource(ctx context.Context,resourceID string)(purchase.Resource,error) {
	if _,ok:=p.config.Operations["resource_get"]; !ok { return purchase.Resource{},errors.New("provider does not define resource_get operation") }
	response,err:=p.runtime.Do(ctx,p.config,"resource_get",map[string]string{"resource_id":resourceID})
	if err!=nil { return purchase.Resource{},err }
	var resource purchase.Resource
	if err:=json.Unmarshal(bytes.TrimSpace(response.Body),&resource); err!=nil { return purchase.Resource{},fmt.Errorf("decode normalized resource: %w",err) }
	if resource.ProviderID=="" { resource.ProviderID=p.ID() }
	return resource,nil
}

func (p *Provider) Renew(ctx context.Context,request purchase.RenewalRequest,resource purchase.Resource)(purchase.Renewal,error) {
	if _,ok:=p.config.Operations["renew"]; !ok { return purchase.Renewal{},errors.New("provider does not define renew operation") }
	response,err:=p.runtime.Do(ctx,p.config,"renew",map[string]any{"request":request,"resource":resource})
	if err!=nil { return purchase.Renewal{},err }
	var renewal purchase.Renewal
	if err:=json.Unmarshal(response.Body,&renewal); err!=nil { return purchase.Renewal{},fmt.Errorf("%w: decode normalized renewal: %v",providerruntime.ErrResultUnknown,err) }
	if renewal.ProviderID=="" { renewal.ProviderID=p.ID() }
	return renewal,nil
}
