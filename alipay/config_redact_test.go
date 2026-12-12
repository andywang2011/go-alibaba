package alipay

import (
	"fmt"
	"strings"
	"testing"
)

func TestConfigStringMasksSecrets(t *testing.T) {
	c := Config{AppID: "app", PrivateKey: "PRIVATE-KEY-MATERIAL", AesKey: "AES-KEY-MATERIAL"}
	for _, s := range []string{c.String(), fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c)} {
		if strings.Contains(s, "PRIVATE-KEY-MATERIAL") || strings.Contains(s, "AES-KEY-MATERIAL") {
			t.Fatalf("secret leaked: %s", s)
		}
		if !strings.Contains(s, "app") {
			t.Fatalf("AppID missing: %s", s)
		}
	}
}
