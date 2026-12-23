package licence

import "testing"

func TestDecodeLicenceRejectsInvalidContent(t *testing.T) {
	var l Licence
	if err := DecodeLicence("", &l); err == nil {
		t.Fatal("empty content should fail")
	}
	if err := DecodeLicence("not-valid-base64!!!", &l); err == nil {
		t.Fatal("garbage content should fail")
	}
	if err := DecodeLicence("YWJj", &l); err == nil { // base64("abc") 非块长度
		t.Fatal("invalid ciphertext should fail")
	}
}

func TestEncryptDecodeLicenceRoundTrip(t *testing.T) {
	content, err := BuildLicence("ACME", 20260101, 20991231, []string{"MACHINE"}, map[string]string{"k": "v"})
	if err != nil {
		t.Fatal(err)
	}
	if content == "" {
		t.Fatal("BuildLicence returned empty")
	}
	var l Licence
	if err := DecodeLicence(content, &l); err != nil {
		t.Fatalf("DecodeLicence: %v", err)
	}
	if l.CompanyName != "ACME" || l.Args["k"] != "v" || len(l.MachineCodes) != 1 {
		t.Fatalf("unexpected licence: %+v", l)
	}
}
