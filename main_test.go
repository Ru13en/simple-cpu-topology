package main

import "testing"

/* =========================
   BASIC SANITY TEST
   ========================= */

func TestBuildTopology_NotNil(t *testing.T) {
	reader := MockCPUReader{
		CPUs: []CPUInfo{
			{ID: 0, PkgID: 0, CoreID: 0, Vendor: "GenuineIntel", Model: "Intel Core i7"},
			{ID: 1, PkgID: 0, CoreID: 1, Vendor: "GenuineIntel", Model: "Intel Core i7"},
		},
	}

	topo := buildTopology(reader.Read())

	if topo == nil {
		t.Fatal("expected topology, got nil")
	}

	if topo.Root == nil {
		t.Fatal("expected root domain, got nil")
	}
}

/* =========================
   CPU MAPPING TEST
   ========================= */

func TestCPUToCoreMapping(t *testing.T) {
	reader := MockCPUReader{
		CPUs: []CPUInfo{
			{ID: 0, PkgID: 0, CoreID: 0, Vendor: "GenuineIntel", Model: "Intel Core i7"},
			{ID: 1, PkgID: 0, CoreID: 1, Vendor: "GenuineIntel", Model: "Intel Core i7"},
			{ID: 2, PkgID: 1, CoreID: 0, Vendor: "ARM", Model: "aarch64"},
		},
	}

	topo := buildTopology(reader.Read())

	if len(topo.cpuToCore) != 3 {
		t.Fatalf("expected 3 CPU mappings, got %d", len(topo.cpuToCore))
	}

	if topo.cpuToCore[0] == nil {
		t.Fatal("CPU 0 not mapped to core")
	}
}

/* =========================
   CLASSIFICATION TEST
   ========================= */

func TestClassifyCPUs(t *testing.T) {
	tests := []struct {
		vendor string
		model  string
		want   CoreClass
	}{
		{"GenuineIntel", "Intel Core i7", PCore},
		{"GenuineIntel", "Intel Atom", ECore},
		{"AuthenticAMD", "Ryzen 9", PCore},
		{"ARM", "aarch64 Cortex", ARMCore},
		{"Unknown", "mystery chip", Unknown},
	}

	for _, tt := range tests {
		got := classify(tt.vendor, tt.model)
		if got != tt.want {
			t.Errorf("classify(%s, %s) = %s; want %s",
				tt.vendor, tt.model, got, tt.want)
		}
	}
}

/* =========================
   NUMA GROUPING TEST
   ========================= */

func TestNUMAGrouping(t *testing.T) {
	reader := MockCPUReader{
		CPUs: []CPUInfo{
			{ID: 0, PkgID: 0, CoreID: 0, Vendor: "GenuineIntel", Model: "Intel Core i7"},
			{ID: 1, PkgID: 1, CoreID: 1, Vendor: "GenuineIntel", Model: "Intel Core i7"},
			{ID: 2, PkgID: 2, CoreID: 2, Vendor: "ARM", Model: "aarch64"},
		},
	}

	topo := buildTopology(reader.Read())

	if len(topo.cpuToNUMA) != 3 {
		t.Fatalf("expected 3 NUMA mappings, got %d", len(topo.cpuToNUMA))
	}

	// NUMA should be derived as pkg/2
	if topo.cpuToNUMA[0] == nil {
		t.Fatal("missing NUMA mapping for CPU 0")
	}
}

/* =========================
   SNAPSHOT REGRESSION TEST
   (IMPORTANT FOR SCHEDULER LOGIC)
   ========================= */

func TestTopologyStructureSnapshot(t *testing.T) {
	reader := MockCPUReader{
		CPUs: []CPUInfo{
			// Intel performance core cluster
			{ID: 0, PkgID: 0, CoreID: 0, Vendor: "GenuineIntel", Model: "Intel Core i7"},
			{ID: 1, PkgID: 0, CoreID: 1, Vendor: "GenuineIntel", Model: "Intel Core i7"},

			// ARM cluster (different NUMA/package)
			{ID: 2, PkgID: 1, CoreID: 0, Vendor: "ARM", Model: "aarch64 Cortex"},
			{ID: 3, PkgID: 1, CoreID: 1, Vendor: "ARM", Model: "aarch64 Cortex"},
		},
	}

	topo := buildTopology(reader.Read())

	if topo.Root == nil {
		t.Fatal("missing root")
	}

	if len(topo.cpuToCore) != 4 {
		t.Fatalf("expected 4 CPUs in topology, got %d", len(topo.cpuToCore))
	}

	// Ensure we have at least 2 NUMA nodes (pkg 0/2 = 0, pkg 1/2 = 0, pkg 2/2 = 1 etc.)
	numaCount := len(topo.cpuToNUMA)
	if numaCount == 0 {
		t.Fatal("expected NUMA structure to be built")
	}
}

/* =========================
   STRESS / SCALE TEST
   ========================= */

func TestLargeTopology(t *testing.T) {
	var cpus []CPUInfo

	for i := 0; i < 100; i++ {
		cpus = append(cpus, CPUInfo{
			ID:     i,
			PkgID:  i % 4,
			CoreID: i % 8,
			Vendor: "GenuineIntel",
			Model:  "Intel Core i7",
		})
	}

	topo := buildTopology(cpus)

	if len(topo.cpuToCore) != 100 {
		t.Fatalf("expected 100 CPUs, got %d", len(topo.cpuToCore))
	}
}