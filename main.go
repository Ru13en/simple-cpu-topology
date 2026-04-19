package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type DomainType string

const (
	SysDomain     DomainType = "system"
	NUMADomain    DomainType = "numa"
	PkgDomain     DomainType = "package"
	ComputeDomain DomainType = "compute"
	CoreDomain    DomainType = "core"
	ThreadDomain  DomainType = "thread"
)

type CoreClass string

const (
	PCore   CoreClass = "p-core"
	ECore   CoreClass = "e-core"
	ARMCore CoreClass = "arm-core"
	Unknown CoreClass = "unknown"
)

type CPUInfo struct {
	ID        int
	PkgID     int
	NUMAID    int
	CoreID    int
	ClusterID int
	LLCID     int
	Vendor    string
	Model     string
}

type Domain struct {
	Type     DomainType
	ID       int
	Children map[int]*Domain
	CPUs     []int

	Class       CoreClass
	LatencyCost float64
}

type Topology struct {
	Root *Domain

	cpuToCore map[int]*Domain
	cpuToPkg  map[int]*Domain
	cpuToNUMA map[int]*Domain
}

/* =========================
   CPU SOURCE ABSTRACTION
   ========================= */

type CPUReader interface {
	Read() []CPUInfo
}

/* Real system reader */
type SystemCPUReader struct{}

func (r SystemCPUReader) Read() []CPUInfo {
	return readCPUInfo()
}

/* Mock reader for tests */
type MockCPUReader struct {
	CPUs []CPUInfo
}

func (m MockCPUReader) Read() []CPUInfo {
	return m.CPUs
}

/* =========================
   DOMAIN HELPERS
   ========================= */

func newDomain(t DomainType, id int) *Domain {
	return &Domain{
		Type:     t,
		ID:       id,
		Children: make(map[int]*Domain),
	}
}

func getOrCreate(p *Domain, t DomainType, id int) *Domain {
	if d, ok := p.Children[id]; ok {
		return d
	}
	d := newDomain(t, id)
	p.Children[id] = d
	return d
}

/* =========================
   SYSFS READER (REAL OS)
   ========================= */

func readInt(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return -1
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return -1
	}
	return v
}

func readNUMAID(cpuPath string) int {
	files, err := os.ReadDir(cpuPath)
	if err != nil {
		return -1
	}

	for _, f := range files {
		if strings.HasPrefix(f.Name(), "node") {
			idStr := strings.TrimPrefix(f.Name(), "node")
			id, err := strconv.Atoi(idStr)
			if err == nil {
				return id
			}
		}
	}
	return -1
}

func readCPUInfo() []CPUInfo {
	var cpus []CPUInfo

	for i := 0; i < 512; i++ {
		path := fmt.Sprintf("/sys/devices/system/cpu/cpu%d", i)
		if _, err := os.Stat(path); err != nil {
			break
		}

		c := CPUInfo{ID: i}

		c.PkgID = readInt(path + "/topology/physical_package_id")
		c.NUMAID = readNUMAID(path)
		c.CoreID = readInt(path + "/topology/core_id")
		c.ClusterID = readInt(path + "/topology/cluster_id")
		c.LLCID = readInt(path + "/topology/llc_id")

		c.Vendor, c.Model = readVendorModel()

		cpus = append(cpus, c)
	}

	return cpus
}

func readVendorModel() (string, string) {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return "", ""
	}
	defer f.Close()

	sc := bufio.NewScanner(f)

	var vendor, model string

	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "vendor_id") {
			vendor = strings.TrimSpace(strings.Split(l, ":")[1])
		}
		if strings.HasPrefix(l, "model name") {
			model = strings.TrimSpace(strings.Split(l, ":")[1])
		}
	}

	return vendor, model
}

/* =========================
   CLASSIFICATION
   ========================= */

func classify(vendor, model string) CoreClass {
	m := strings.ToLower(model)

	if strings.Contains(vendor, "GenuineIntel") {
		if strings.Contains(m, "atom") {
			return ECore
		}
		return PCore
	}

	if strings.Contains(vendor, "AuthenticAMD") {
		return PCore
	}

	if strings.Contains(m, "arm") || strings.Contains(m, "aarch64") {
		return ARMCore
	}

	return Unknown
}

/* =========================
   ARM CLUSTER LOGIC
   ========================= */

func computeARMCluster(c CPUInfo) int {
	if c.ClusterID >= 0 {
		return c.ClusterID
	}
	if c.LLCID >= 0 {
		return c.LLCID
	}
	if c.PkgID >= 0 {
		return c.PkgID
	}
	return 0
}

/* =========================
   TOPOLOGY BUILD (PURE LOGIC)
   ========================= */

func buildTopology(cpus []CPUInfo) *Topology {
	t := &Topology{
		Root:      newDomain(SysDomain, 0),
		cpuToCore: map[int]*Domain{},
		cpuToPkg:  map[int]*Domain{},
		cpuToNUMA: map[int]*Domain{},
	}

	groupMap := map[string]*Domain{}

	for _, cpu := range cpus {

		pkg := cpu.PkgID
		if pkg < 0 {
			pkg = 0
		}
		pkgD  := getOrCreate(t.Root, PkgDomain, pkg)

		numa := cpu.NUMAID
		if numa < 0 {
			numa = 0 // fallback if NUMA not available
		}
		numaD := getOrCreate(t.Root, NUMADomain, numa)

		cluster := computeARMCluster(cpu)
		core := cpu.CoreID
		if core < 0 {
			core = cpu.ID
		}
		
		class := classify(cpu.Vendor, cpu.Model)

		key := fmt.Sprintf("pkg%d-cluster%d-class%s", pkg, cluster, class)

		var compute *Domain
		if d, ok := groupMap[key]; ok {
			compute = d
		} else {
			compute = getOrCreate(pkgD, ComputeDomain, len(groupMap))
			groupMap[key] = compute
		}

		coreD := getOrCreate(compute, CoreDomain, core)
		coreD.Class = class

		switch class {
		case PCore:
			coreD.LatencyCost = 1.0
		case ECore:
			coreD.LatencyCost = 1.6
		case ARMCore:
			coreD.LatencyCost = 1.3
		default:
			coreD.LatencyCost = 1.2
		}

		thread := getOrCreate(coreD, ThreadDomain, cpu.ID)
		thread.CPUs = append(thread.CPUs, cpu.ID)

		t.cpuToCore[cpu.ID] = coreD
		t.cpuToPkg[cpu.ID] = pkgD
		t.cpuToNUMA[cpu.ID] = numaD
	}

	return t
}

/* =========================
   PRINT
   ========================= */

func print(d *Domain, indent string) {
	fmt.Printf("%s[%s %d] CPUs=%v class=%s cost=%.2f\n",
		indent, d.Type, d.ID, d.CPUs, d.Class, d.LatencyCost)

	for _, c := range d.Children {
		print(c, indent+"  ")
	}
}

/* =========================
   RUN PIPELINE
   ========================= */

func run(reader CPUReader) {
	cpus := reader.Read()

	fmt.Println("CPUs detected:", len(cpus))

	t := buildTopology(cpus)

	fmt.Println("\n=== TOPOLOGY ===")
	print(t.Root, "")
}

/* =========================
   MAIN
   ========================= */

func main() {
	run(SystemCPUReader{})
}
