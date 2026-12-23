//go:build integration && roundtrip

package storage

import (
	"sort"
	"strings"
	"testing"
)

// what the instance declares, against what default.gel declares
//
//	Read-only. It answers how far the branch's schema has drifted from the file,
//	which decides whether a migration is two statements or a history.
func Test_WhatTheInstanceDeclares(t *testing.T) {

	if *gelOptions == "" || *gelBranch == "" {
		t.Skip("-gel-options and -gel-branch are both needed")
	}

	storage := New(false)
	if err := storage.InitDatabases(*gelOptions, *gelBranch); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}

	type prop struct {
		Name string `gel:"name"`
	}
	type objectType struct {
		Name       string `gel:"name"`
		Properties []prop `gel:"properties"`
		Links      []prop `gel:"links"`
	}

	//	the concrete types only: an abstract one, such as Test, holds no
	//	object and is not among the types the file is compared on
	var types []objectType
	query := `select schema::ObjectType {
		name,
		properties: { name } filter not .name = 'id',
		links: { name } filter not .name = '__type__'
	} filter .name like 'default::%' and not .abstract order by .name`
	if err := storage.client.Query(storage.ctx, query, &types); err != nil {
		t.Fatalf("introspecting: %v", err)
	}

	//	und was default.gel sagt, aus demselben Leser, den schema_test.go nutzt
	//	which types default.gel declares at all
	//
	//	A branch may hold a type the file does not know - main still has
	//	Storage, which became System on 2026-10-11 - and that is a difference
	//	to report rather than a reason to stop. schemaOf fatals on a type it
	//	cannot find, so it is only asked about the ones that are there.
	//
	//	Off otherTypes and not a list of its own. It was a third copy of the
	//	eight names until 2026-10-14, and Header - the ninth - showed what that
	//	costs: this test read "the same" eight times and passed, for a file
	//	that declared a type the branch did not have.
	declared := map[string]bool{"Requirement": true}
	for _, typeUnderTest := range otherTypes {
		declared[typeUnderTest.name] = true
	}

	//	a type default.gel declares and the branch does not have
	//
	//	The loop below walks what the instance answered, so a type that is
	//	only in the file was never reached and never mentioned. That is the
	//	drift a schema change makes, and it is the one this report is read
	//	for.
	onBranch := map[string]bool{}
	for _, got := range types {
		onBranch[strings.TrimPrefix(got.Name, "default::")] = true
	}
	var missing []string
	for name := range declared {
		if !onBranch[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	for _, name := range missing {
		t.Logf("%-12s in default.gel and not on the branch - apply the schema", name)
	}

	for _, got := range types {
		short := strings.TrimPrefix(got.Name, "default::")
		if !declared[short] {
			t.Logf("%-12s %2d properties, %d links - on the branch and not in default.gel",
				short, len(got.Properties), len(got.Links))
			continue
		}
		fileProps, fileLinks := schemaOf(t, short)

		have := map[string]bool{}
		for _, p := range got.Properties {
			have[p.Name] = true
		}
		var onlyInstance, onlyFile []string
		for name := range have {
			if _, there := fileProps[name]; !there {
				onlyInstance = append(onlyInstance, name)
			}
		}
		for name := range fileProps {
			if !have[name] {
				onlyFile = append(onlyFile, name)
			}
		}
		sort.Strings(onlyInstance)
		sort.Strings(onlyFile)

		haveLink := map[string]bool{}
		for _, l := range got.Links {
			haveLink[l.Name] = true
		}
		var linkOnlyInstance, linkOnlyFile []string
		for name := range haveLink {
			if _, there := fileLinks[name]; !there {
				linkOnlyInstance = append(linkOnlyInstance, name)
			}
		}
		for name := range fileLinks {
			if !haveLink[name] {
				linkOnlyFile = append(linkOnlyFile, name)
			}
		}
		sort.Strings(linkOnlyInstance)
		sort.Strings(linkOnlyFile)

		if len(onlyInstance)+len(onlyFile)+len(linkOnlyInstance)+len(linkOnlyFile) == 0 {
			t.Logf("%-12s %2d properties, %d links - the same", short,
				len(got.Properties), len(got.Links))
			continue
		}
		t.Logf("%-12s only on the instance: props %v links %v | only in default.gel: props %v links %v",
			short, onlyInstance, linkOnlyInstance, onlyFile, linkOnlyFile)
	}
}
