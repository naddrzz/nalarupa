//go:build windows

package browser

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modKernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procCreateJobObjectW        = modKernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject = modKernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObj   = modKernel32.NewProc("AssignProcessToJobObject")
	procOpenProcess             = modKernel32.NewProc("OpenProcess")
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x00002000
	processSetQuota                   = 0x0100
	processTerminate                  = 0x0001
)

type jobobjectBasicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCounters struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

type jobobjectExtendedLimitInformationStruct struct {
	BasicLimitInformation jobobjectBasicLimitInformation
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

// ProcessJob wraps a Windows Job Object configured with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
// so Chromium child/renderer/GPU processes never outlive Nalarupa on cancel or crash.
type ProcessJob struct {
	handle syscall.Handle
}

// NewProcessJob creates an unnamed Windows Job Object with kill-on-close enabled.
func NewProcessJob() (*ProcessJob, error) {
	h, _, callErr := procCreateJobObjectW.Call(0, 0)
	if h == 0 {
		return nil, fmt.Errorf("CreateJobObjectW: %w", callErr)
	}
	var info jobobjectExtendedLimitInformationStruct
	info.BasicLimitInformation.LimitFlags = jobObjectLimitKillOnJobClose
	ok, _, callErr := procSetInformationJobObject.Call(
		h,
		jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
	)
	if ok == 0 {
		_ = syscall.CloseHandle(syscall.Handle(h))
		return nil, fmt.Errorf("SetInformationJobObject: %w", callErr)
	}
	return &ProcessJob{handle: syscall.Handle(h)}, nil
}

// AssignPID binds pid (and its child processes) to this Job Object without touching AdditionalInheritedHandles.
func (j *ProcessJob) AssignPID(pid int) error {
	if j == nil || j.handle == 0 || pid <= 0 {
		return nil
	}
	ph, _, callErr := procOpenProcess.Call(processSetQuota|processTerminate, 0, uintptr(uint32(pid)))
	if ph == 0 {
		return fmt.Errorf("OpenProcess(%d): %w", pid, callErr)
	}
	defer func() { _ = syscall.CloseHandle(syscall.Handle(ph)) }()

	ok, _, callErr := procAssignProcessToJobObj.Call(uintptr(j.handle), ph)
	if ok == 0 {
		return fmt.Errorf("AssignProcessToJobObject(%d): %w", pid, callErr)
	}
	return nil
}

// Close closes the Job Object handle, terminating every assigned process in the tree.
func (j *ProcessJob) Close() error {
	if j == nil || j.handle == 0 {
		return nil
	}
	h := j.handle
	j.handle = 0
	return syscall.CloseHandle(h)
}
