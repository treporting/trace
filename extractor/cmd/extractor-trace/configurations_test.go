//go:build unit

package main

import (
	"testing"

	"github.com/treporting/connector/configuration"
)

// the configurations of treporting's own imports are what Parse accepts
func Test_Parse_TheConfigurationsOfTreporting(t *testing.T) {

	for _, file := range []string{"process-and-tools.yaml", "product.yaml"} {
		if _, _, err := configuration.Read("configurations/" + file); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
}

// PROC is not verified, every other column is
//
//	verification_method: false on the column, left out it is true - see
//	configuration.Column.Verified.
func Test_Parse_OnlyTheRulesAreNotVerified(t *testing.T) {

	config, _, err := configuration.Read("configurations/process-and-tools.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, column := range config.Head {
		if want := column.Name != "PROC"; column.Verified() != want {
			t.Errorf("%s verified %v, want %v", column.Name, column.Verified(), want)
		}
	}
}
