package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckAllRejectsUnmanagedDomainTopology(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "access", "domain", "tenant.go"), "package domain\n")

	count, err := CheckAll(internal)
	if err == nil || !strings.Contains(err.Error(), "UNMANAGED_DOMAIN_TOPOLOGY") {
		t.Fatalf("CheckAll error=%v, want UNMANAGED_DOMAIN_TOPOLOGY", err)
	}
	if count != 0 {
		t.Fatalf("managed count=%d want 0", count)
	}
}

func TestCheckRejectsUnmanagedDomainTopology(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "access", "domain", "tenant.go"), "package domain\n")

	if err := Check(internal); err == nil || !strings.Contains(err.Error(), "UNMANAGED_DOMAIN_TOPOLOGY") {
		t.Fatalf("Check error=%v, want UNMANAGED_DOMAIN_TOPOLOGY", err)
	}
}

func TestRegenerateAllRejectsUnmanagedDomainTopology(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "access", "domain", "model.go"), "package domain\n")

	count, err := RegenerateAll(internal)
	if err == nil || !strings.Contains(err.Error(), "UNMANAGED_DOMAIN_TOPOLOGY") {
		t.Fatalf("RegenerateAll error=%v, want UNMANAGED_DOMAIN_TOPOLOGY", err)
	}
	if count != 0 {
		t.Fatalf("managed count=%d want 0", count)
	}
}

func TestCoverageExemptionAllowsIntentionalUnmanagedDomain(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "legacy", "domain", "model.go"), "package domain\n")
	writeCoverageTestContract(t, root, CoverageContract{
		SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions: []CoverageExemption{{
			Domain: "legacy",
			Reason: "migration is tracked separately",
			Owner:  "platform",
		}},
	})

	entries, err := ValidateCoverage(internal)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].State != CoverageExempt || entries[0].Domain != "legacy" {
		t.Fatalf("unexpected coverage entries: %#v", entries)
	}
	count, err := CheckAll(internal)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("managed count=%d want 0", count)
	}
}

func TestCoverageClassifiesGeneratedDomainAsManaged(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	if err := Generate(Options{Name: "catalog", Root: internal, Global: true}); err != nil {
		t.Fatal(err)
	}

	entries, err := ValidateCoverage(internal)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].State != CoverageManaged || entries[0].Domain != "catalog" {
		t.Fatalf("unexpected coverage entries: %#v", entries)
	}
	count, err := CheckAll(internal)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("managed count=%d want 1", count)
	}
}

func TestCoverageDoesNotClassifyOrdinaryInternalPackageAsDomain(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "runtime", "cache.go"), "package runtime\n")

	entries, err := ValidateCoverage(internal)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("ordinary internal package classified as domain: %#v", entries)
	}
}

func TestCoverageDoesNotClassifyApplicationCompilerTopologyAsDomain(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "tenant", "application", "service.go"), "package application\n")
	writeCoverageTestFile(t, filepath.Join(internal, "tenant", "policy", "authorization.go"), "package policy\n")
	writeCoverageTestFile(t, filepath.Join(internal, "tenant", "transport", "http.go"), "package transport\n")

	entries, err := ValidateCoverage(internal)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("application/compiler output classified as Domain compiler surface: %#v", entries)
	}
	count, err := CheckAll(internal)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("managed count=%d want 0", count)
	}
}

func TestCoverageRejectsExemptionForManagedDomain(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	if err := Generate(Options{Name: "catalog", Root: internal, Global: true}); err != nil {
		t.Fatal(err)
	}
	writeCoverageTestContract(t, root, CoverageContract{
		SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions:    []CoverageExemption{{Domain: "catalog", Reason: "invalid overlap"}},
	})

	_, err := ValidateCoverage(internal)
	if err == nil || !strings.Contains(err.Error(), "DOMAIN_COVERAGE_CONFLICT") {
		t.Fatalf("ValidateCoverage error=%v, want DOMAIN_COVERAGE_CONFLICT", err)
	}
}

func TestCoverageRejectsStaleExemption(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	writeCoverageTestContract(t, root, CoverageContract{
		SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions:    []CoverageExemption{{Domain: "missing", Reason: "stale declaration"}},
	})

	_, err := ValidateCoverage(internal)
	if err == nil || !strings.Contains(err.Error(), "DOMAIN_EXEMPTION_TARGET_INVALID") {
		t.Fatalf("ValidateCoverage error=%v, want DOMAIN_EXEMPTION_TARGET_INVALID", err)
	}
}

func TestCoverageExemptionRequiresReason(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "legacy", "domain", "model.go"), "package domain\n")
	writeCoverageTestContract(t, root, CoverageContract{
		SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions:    []CoverageExemption{{Domain: "legacy"}},
	})

	_, err := ValidateCoverage(internal)
	if err == nil || !strings.Contains(err.Error(), "requires a reason") {
		t.Fatalf("ValidateCoverage error=%v, want missing-reason rejection", err)
	}
}

func TestCoverageRejectsNonCanonicalExemptionWhitespace(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "legacy", "domain", "model.go"), "package domain\n")
	writeCoverageTestContract(t, root, CoverageContract{
		SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions: []CoverageExemption{{
			Domain: " legacy",
			Reason: "migration is tracked separately",
		}},
	})

	_, err := ValidateCoverage(internal)
	if err == nil || !strings.Contains(err.Error(), "non-canonical whitespace") {
		t.Fatalf("ValidateCoverage error=%v, want non-canonical whitespace rejection", err)
	}
}

func TestCoverageAcceptsRegisteredFlatAndNestedDomains(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "flat", "domain", "model.go"), "package domain\n")
	writeCoverageTestFile(t, filepath.Join(internal, "modules", "nested", "domain", "model.go"), "package domain\n")
	writeCoverageTestFile(t, filepath.Join(internal, "modules", "ordinary", "cache.go"), "package ordinary\n")
	writeCoverageTestContract(t, root, CoverageContract{SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions: []CoverageExemption{{Domain: "flat", Reason: "handwritten"}, {Domain: "nested", Reason: "handwritten"}},
	})
	entries, err := ValidateCoverage(internal)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Domain != "flat" || entries[1].Domain != "nested" || entries[1].State != CoverageExempt || entries[1].Root != filepath.Join(internal, "modules", "nested") {
		t.Fatalf("unexpected coverage entries: %#v", entries)
	}
	if count, err := CheckAll(internal); err != nil || count != 0 {
		t.Fatalf("CheckAll count=%d error=%v", count, err)
	}
}

func TestCoverageRejectsUnregisteredNestedDomain(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	writeCoverageTestFile(t, filepath.Join(internal, "modules", "unregistered", "domain", "model.go"), "package domain\n")
	if _, err := CheckAll(internal); err == nil || !strings.Contains(err.Error(), "UNMANAGED_DOMAIN_TOPOLOGY") || !strings.Contains(err.Error(), `domain "unregistered"`) {
		t.Fatalf("CheckAll error=%v, want nested unregistered domain rejection", err)
	}
}

func TestCoverageRejectsAmbiguousFlatAndNestedNames(t *testing.T) {
	root, internal := newCoverageTestProject(t)
	for _, path := range []string{filepath.Join(internal, "same"), filepath.Join(internal, "modules", "same")} {
		writeCoverageTestFile(t, filepath.Join(path, "domain", "model.go"), "package domain\n")
	}
	writeCoverageTestContract(t, root, CoverageContract{SchemaVersion: DomainCoverageSchemaVersion,
		Exemptions: []CoverageExemption{{Domain: "same", Reason: "handwritten"}},
	})
	if _, err := ValidateCoverage(internal); err == nil || !strings.Contains(err.Error(), "DOMAIN_COVERAGE_DUPLICATE") {
		t.Fatalf("ValidateCoverage error=%v, want duplicate domain rejection", err)
	}
}

func TestNestedManagedDomainIsCheckedAndAudited(t *testing.T) {
	_, internal := newCoverageTestProject(t)
	modules := filepath.Join(internal, "modules")
	if err := Generate(Options{Name: "catalog", Root: modules, Global: true}); err != nil {
		t.Fatal(err)
	}
	if count, err := CheckAll(internal); err != nil || count != 1 {
		t.Fatalf("CheckAll count=%d error=%v", count, err)
	}
	paths, err := GeneratedPaths(internal)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(paths, "\n"), "modules/catalog/domain.json") {
		t.Fatalf("nested manifest missing from generated ownership: %#v", paths)
	}
	generated := firstDomainGeneratedGoFile(t, filepath.Join(modules, "catalog"))
	if err := os.WriteFile(generated, []byte("package domain\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckAll(internal); err == nil || !strings.Contains(err.Error(), "generated drift") {
		t.Fatalf("CheckAll error=%v, want nested generated drift", err)
	}
	issues, err := InspectGeneratedArtifacts(internal)
	if err != nil {
		t.Fatal(err)
	}
	assertGeneratedIssue(t, issues, GeneratedOwnershipConflict)
	if count, err := RegenerateAll(internal); err != nil || count != 1 {
		t.Fatalf("RegenerateAll count=%d error=%v", count, err)
	}
	if count, err := CheckAll(internal); err != nil || count != 1 {
		t.Fatalf("CheckAll after regeneration count=%d error=%v", count, err)
	}
}

func newCoverageTestProject(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/coverage\n\ngo 1.25\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	internal := filepath.Join(root, "internal")
	if err := os.MkdirAll(internal, 0o750); err != nil {
		t.Fatal(err)
	}
	return root, internal
}

func writeCoverageTestContract(t *testing.T, root string, contract CoverageContract) {
	t.Helper()
	contents, err := json.MarshalIndent(contract, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	contents = append(contents, '\n')
	writeCoverageTestFile(t, filepath.Join(root, filepath.FromSlash(DomainCoverageRelativePath)), string(contents))
}

func writeCoverageTestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o640); err != nil {
		t.Fatal(err)
	}
}
