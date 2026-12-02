package compatibility

import (
	"log"
	"slices"
	"testing"

	apiversions "github.com/Juniper/terraform-provider-apstra/apstra/api_versions"
)

func TestSupportedApiVersions(t *testing.T) {
	expected := []string{
		apiversions.Apstra500,
		apiversions.Apstra501,
		apiversions.Apstra510,
		apiversions.Apstra600,
		apiversions.Apstra610,
		apiversions.Apstra611,
		apiversions.Apstra612,
		apiversions.Apstra620,
		apiversions.Apstra621,
	}

	result := SupportedApiVersions()

	if !slices.Equal(expected, result) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

func TestSupportedApiVersionsPretty(t *testing.T) {
	expected := apiversions.Apstra500 + ", " +
		apiversions.Apstra501 + ", " +
		apiversions.Apstra510 + ", " +
		apiversions.Apstra600 + ", " +
		apiversions.Apstra610 + ", " +
		apiversions.Apstra611 + ", " +
		apiversions.Apstra612 + ", " +
		apiversions.Apstra620 + " and " +
		apiversions.Apstra621

	result := SupportedApiVersionsPretty()
	log.Println(result)
	if expected != result {
		t.Fatalf("expected:\n%q\ngot:\n%q", expected, result)
	}
}
