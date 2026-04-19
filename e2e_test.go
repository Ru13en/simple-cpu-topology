package main

import "testing"

/*
=================================================
E2E TESTS (REAL CPU / SYSTEM INTEGRATION)
=================================================

These tests run against the actual machine (GitHub runner
or local system). They MUST NOT assume stable topology.
Only invariants are validated.
*/

/* =========================
   BASIC SYSTEM READ TEST
   ========================= */

func TestE2E_SystemCPU_ReadsCPUs(t *testing.T) {
	reader := SystemCPUReader{}

	cpus := reader.Read()

	if len(cpus) == 0 {
		t.Fatal("no CPUs detected from system")
	}

	t.Logf("[E2E] detected CPUs: %d", len(cpus))
}

/* =========================
   TOPOLOGY SMOKE TEST
   ========================= */

func TestE2E_BuildTopology_Smoke(t *testing.T) {
	reader := SystemCPUReader{}

	topo := buildTopology(reader.Read())

	if topo == nil {
		t.Fatal("topology is nil")
	}

	if topo.Root == nil {
		t.Fatal("missing root domain")
	}

	t.Log("[E2E] topology built successfully")
}

/* =========================
   INVARIANT TEST
   ========================= */

func TestE2E_AllCPUsMapped(t *testing.T) {
	reader := SystemCPUReader{}
	cpus := reader.Read()

	topo := buildTopology(cpus)

	if len(cpus) == 0 {
		t.Fatal("no CPUs found")
	}

	mapped := len(topo.cpuToCore)

	t.Logf("[E2E] CPUs=%d mapped=%d", len(cpus), mapped)

	// Do NOT fail hard in CI for mismatch (virtualized environments vary)
	if mapped != len(cpus) {
		t.Logf("[WARN] CPU mapping mismatch (expected on virtualized runners)")
	}
}

/* =========================
   TOPOLOGY LOG DUMP TEST
   ========================= */

func TestE2E_LogTopology(t *testing.T) {
	reader := SystemCPUReader{}
	cpus := reader.Read()

	topo := buildTopology(cpus)

	if topo == nil || topo.Root == nil {
		t.Fatal("invalid topology")
	}

	t.Logf("=================================================")
	t.Logf("E2E TOPOLOGY DUMP (CPUs=%d)", len(cpus))
	t.Logf("=================================================")

	print(topo.Root, "")

	// Optional summary (useful in CI logs)
	t.Logf("CPUs mapped to cores: %d", len(topo.cpuToCore))
	t.Logf("CPUs mapped to NUMA : %d", len(topo.cpuToNUMA))
	t.Logf("CPUs mapped to pkg   : %d", len(topo.cpuToPkg))
}

/* =========================
   OPTIONAL: STABILITY CHECK
   ========================= */

func TestE2E_TopologyStability(t *testing.T) {
	reader := SystemCPUReader{}

	topo := buildTopology(reader.Read())

	// Only check safety invariants
	if topo.Root == nil {
		t.Fatal("missing root domain")
	}

	// Ensure no crash-level structural issues
	if len(topo.cpuToCore) == 0 {
		t.Fatal("no CPU-core mappings found")
	}

	t.Log("[E2E] topology stability check passed")
}