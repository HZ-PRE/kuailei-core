package ray2sing

import (
	"context"
	"fmt"
	"github.com/sagernet/sing-box/option"
	"strconv"
	"strings"
)

func GenerateConfigLite(input string, _ bool) (*option.Options, error) {
	outbounds := []option.Outbound{}
	for _, config := range expandDecodedConfig(input) {
		if strings.Contains(config, " -> ") {
			return nil, fmt.Errorf("proxy chains are not supported")
		}
		if !strings.HasPrefix(config, "vlex://") {
			return nil, fmt.Errorf("unsupported proxy protocol, use VLEX links or SS+ JSON")
		}
		out, err := VlexSingbox(config)
		if err != nil {
			return nil, fmt.Errorf("invalid VLEX configuration: %w", err)
		}
		if out.Tag == "" {
			out.Tag = out.Type
		}
		out.Tag += " § " + strconv.Itoa(len(outbounds))
		outbounds = append(outbounds, *out)
	}
	if len(outbounds) == 0 {
		return nil, fmt.Errorf("no outbounds found")
	}
	return &option.Options{Outbounds: outbounds}, nil
}

func Ray2Singbox(ctx context.Context, configs string, useXrayWhenPossible bool) (out []byte, err error) {
	convertedData, err := Ray2SingboxOptions(ctx, configs, useXrayWhenPossible)
	if err != nil {
		return nil, err
	}
	return convertedData.MarshalJSONContext(ctx)
}
func Ray2SingboxOptions(_ context.Context, configs string, _ bool) (*option.Options, error) {
	return GenerateConfigLite(configs, false)
}
