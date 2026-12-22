package toolhandler

import (
	"context"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/purchase"
)

type Handler struct { purchases *purchase.Service }

func New(purchases *purchase.Service) (*Handler,error) {
	if purchases==nil { return nil,errors.New("purchase service is required") }
	return &Handler{purchases:purchases},nil
}

// Call is the protocol-neutral entry point used by CLI and future MCP adapters.
func (h *Handler) Call(ctx context.Context,name string,input json.RawMessage)(any,error) {
	switch name {
	case "purchase":
		var request purchase.Request
		if err:=decode(input,&request); err!=nil { return nil,err }
		return h.purchases.Purchase(ctx,request)
	case "resource.renew":
		var request purchase.RenewalRequest
		if err:=decode(input,&request); err!=nil { return nil,err }
		return h.purchases.Renew(ctx,request)
	default:
		return nil,fmt.Errorf("unknown tool %q",name)
	}
}

func decode(input []byte,target any) error {
	if len(input)==0 { return errors.New("tool input is required") }
	decoder:=json.NewDecoder(bytes.NewReader(input))
	decoder.DisallowUnknownFields()
	if err:=decoder.Decode(target); err!=nil { return fmt.Errorf("decode tool input: %w",err) }
	var extra any
	if err:=decoder.Decode(&extra); err!=io.EOF { if err==nil { return errors.New("tool input must contain one JSON value") }; return fmt.Errorf("decode trailing tool input: %w",err) }
	return nil
}
