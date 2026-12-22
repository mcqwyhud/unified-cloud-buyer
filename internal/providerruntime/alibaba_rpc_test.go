package providerruntime

import (
	"net/url"
	"strings"
	"testing"
)

func TestAlibabaRPCSignerAddsCommonParameters(t *testing.T) {
	target, _ := url.Parse("https://ecs.aliyuncs.com/")
	body, err := signAlibabaRPC(target, "POST", []byte("RegionId=cn-hangzhou&ImageId=test-image"), "RunInstances", "2014-05-26", "test-access-key", "test-access-secret")
	if err != nil { t.Fatal(err) }
	values, err := url.ParseQuery(string(body))
	if err != nil { t.Fatal(err) }
	for key, want := range map[string]string{
		"Action":"RunInstances", "Version":"2014-05-26", "AccessKeyId":"test-access-key",
		"SignatureMethod":"HMAC-SHA1", "SignatureVersion":"1.0", "Format":"JSON",
		"RegionId":"cn-hangzhou", "ImageId":"test-image",
	} {
		if values.Get(key) != want { t.Errorf("%s = %q, want %q", key, values.Get(key), want) }
	}
	if values.Get("Signature") == "" { t.Fatal("signature missing") }
	if strings.Contains(string(body), "test-access-secret") { t.Fatal("secret leaked into request") }
}

func TestAlibabaRPCSignerGETUsesQuery(t *testing.T) {
	target, _ := url.Parse("https://ecs.aliyuncs.com/?RegionId=cn-hangzhou")
	body, err := signAlibabaRPC(target, "GET", nil, "DescribeInstanceTypes", "2014-05-26", "test-access-key", "test-access-secret")
	if err != nil { t.Fatal(err) }
	if len(body) != 0 { t.Fatalf("GET unexpectedly has body: %q", body) }
	values := target.Query()
	if values.Get("Action") != "DescribeInstanceTypes" || values.Get("Signature") == "" { t.Fatalf("missing signed query parameters: %v", values) }
}
