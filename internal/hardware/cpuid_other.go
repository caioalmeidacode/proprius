//go:build !amd64

package hardware

func cpuid(leaf, sub uint32) (eax, ebx, ecx, edx uint32) { return }

func xgetbv() (eax, edx uint32) { return }

const hasCPUID = false
