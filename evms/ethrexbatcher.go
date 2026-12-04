// Copyright 2026 Martin Holst Swende
// This file is part of the goevmlab library.
//
// The library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the goevmlab library. If not, see <http://www.gnu.org/licenses/>.

package evms

import (
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

// The EthrexBatchVM spins up one 'master' instance of the VM, and uses that to
// execute tests: `ethrex-evm statetest` without a path reads test paths from
// stdin, one per line.
type EthrexBatchVM struct {
	EthrexVM
	cmd    *exec.Cmd // the 'master' process
	stdout io.ReadCloser
	stdin  io.WriteCloser
	mu     sync.Mutex
}

func NewEthrexBatchVM(path, name string) Evm {
	return &EthrexBatchVM{
		EthrexVM: EthrexVM{path, name, &VMStat{}},
	}
}

func (evm *EthrexBatchVM) Instance(threadID int) Evm {
	return &EthrexBatchVM{
		EthrexVM: EthrexVM{
			path:  evm.path,
			name:  fmt.Sprintf("%v-%d", evm.name, threadID),
			stats: evm.stats,
		},
	}
}

// start launches the master process; its stderr carries the traces and the
// stateroots.
func (evm *EthrexBatchVM) start(trace bool) error {
	cmd := exec.Command(evm.path, "statetest")
	if trace {
		cmd = exec.Command(evm.path, "statetest", "--trace", "--trace.format=json",
			"--trace.nomemory=true", "--trace.noreturndata=true")
	}
	stdout, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	evm.cmd, evm.stdout, evm.stdin = cmd, stdout, stdin
	return nil
}

// RunStateTest implements the Evm interface
func (evm *EthrexBatchVM) RunStateTest(path string, out io.Writer, speedTest bool) (*tracingResult, error) {
	t0 := time.Now()
	evm.mu.Lock()
	defer evm.mu.Unlock()
	if evm.cmd == nil {
		if err := evm.start(!speedTest); err != nil {
			return &tracingResult{Cmd: evm.path}, err
		}
	}
	_, _ = fmt.Fprintf(evm.stdin, "%v\n", path)
	// copy everything for the _current_ statetest to the given writer
	evm.copyUntilEnd(out, evm.stdout)
	duration, slow := evm.stats.TraceDone(t0)
	return &tracingResult{
			Slow:     slow,
			ExecTime: duration,
			Cmd:      evm.cmd.String()},
		nil
}

func (evm *EthrexBatchVM) Close() {
	if evm.stdin != nil {
		evm.stdin.Close()
	}
	if evm.cmd != nil {
		_ = evm.cmd.Wait()
	}
}

func (evm *EthrexBatchVM) GetStateRoot(path string) (root, command string, err error) {
	evm.mu.Lock()
	defer evm.mu.Unlock()
	if evm.cmd == nil {
		if err := evm.start(false); err != nil {
			return "", evm.path, err
		}
	}
	_, _ = fmt.Fprintf(evm.stdin, "%v\n", path)
	sRoot := evm.copyUntilEnd(io.Discard, evm.stdout)
	return sRoot.StateRoot, evm.cmd.String(), nil
}
