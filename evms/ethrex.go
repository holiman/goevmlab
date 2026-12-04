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
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/ethereum/go-ethereum/log"
)

// EthrexVM is an Evm-interface wrapper around ethrex's `ethrex-evm` binary,
// whose `statetest` command follows geth's `evm statetest`: the same flags, an
// EIP-3155 trace on stderr ended by `{"stateRoot": "0x…"}`, and a JSON array of
// results on stdout. ethrex runs the Merge and later forks only.
//
// Build it from https://github.com/lambdaclass/ethrex with
//
//	cargo build --release -p ethrex-evm   # in tooling/
type EthrexVM struct {
	path string
	name string

	stats *VMStat
}

func NewEthrexVM(path string, name string) Evm {
	return &EthrexVM{
		path:  path,
		name:  name,
		stats: &VMStat{},
	}
}

func (evm *EthrexVM) Instance(int) Evm {
	return evm
}

func (evm *EthrexVM) Name() string {
	return evm.name
}

// GetStateRoot runs the test without tracing and returns the stateroot.
func (evm *EthrexVM) GetStateRoot(path string) (root, command string, err error) {
	cmd := exec.Command(evm.path, "statetest", path)
	data, err := cmd.Output()
	if err != nil {
		return "", cmd.String(), err
	}
	root, err = evm.ParseStateRoot(data)
	if err != nil {
		log.Error("Failed to find stateroot", "vm", evm.Name(), "cmd", cmd.String())
		return "", cmd.String(), err
	}
	return root, cmd.String(), err
}

// ParseStateRoot reads the stateroot from the combined output.
func (evm *EthrexVM) ParseStateRoot(data []byte) (string, error) {
	pattern := []byte(`"stateRoot": "`)
	idx := bytes.Index(data, pattern)
	start := idx + len(pattern)
	end := start + 66
	if idx == -1 || end >= len(data) {
		return "", fmt.Errorf("%v: no stateroot found", evm.Name())
	}
	return string(data[start:end]), nil
}

// RunStateTest implements the Evm interface
func (evm *EthrexVM) RunStateTest(path string, out io.Writer, speedTest bool) (*tracingResult, error) {
	var (
		t0     = time.Now()
		stderr io.ReadCloser
		err    error
		cmd    = exec.Command(evm.path, "statetest", "--trace", "--trace.format=json",
			"--trace.nomemory=true", "--trace.noreturndata=true", path)
	)
	if speedTest {
		cmd = exec.Command(evm.path, "statetest", path)
	}
	if stderr, err = cmd.StderrPipe(); err != nil {
		return &tracingResult{Cmd: cmd.String()}, err
	}
	if err = cmd.Start(); err != nil {
		return &tracingResult{Cmd: cmd.String()}, err
	}
	// copy everything to the given writer
	evm.Copy(out, stderr)
	_, _ = io.ReadAll(stderr)
	err = cmd.Wait()
	duration, slow := evm.stats.TraceDone(t0)

	return &tracingResult{
		Slow:     slow,
		ExecTime: duration,
		Cmd:      cmd.String(),
	}, err
}

func (evm *EthrexVM) Close() {
}

// Copy reads from the reader, does some ethrex-specific filtering and
// outputs items onto the channel
func (evm *EthrexVM) Copy(out io.Writer, input io.Reader) {
	evm.copyUntilEnd(out, input)
}

// copyUntilEnd copies the trace of one test, up to and including its
// stateroot, to out, and returns the stateroot.
func (evm *EthrexVM) copyUntilEnd(out io.Writer, input io.Reader) stateRoot {
	scanner := NewJsonlScanner("ethrex", input, os.Stderr)
	defer scanner.Release()
	var stateRoot stateRoot
	for {
		var elem opLog
		if err := scanner.Next(&elem); err != nil {
			break
		}
		// If we have a stateroot, we're done
		if len(elem.StateRoot1) != 0 {
			stateRoot.StateRoot = elem.StateRoot1
			break
		}
		// The `{"output":…,"gasUsed":…}` line after the steps is not an
		// opcode: its depth is 0.
		if elem.Depth == 0 {
			continue
		}
		// Drop all STOP opcodes as geth does
		if elem.Op == 0x0 {
			continue
		}
		jsondata := CustomMarshal(&elem)
		if _, err := out.Write(append(jsondata, '\n')); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to out: %v\n", err)
		}
	}
	root, _ := json.Marshal(stateRoot)
	if _, err := out.Write(append(root, '\n')); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing to out: %v\n", err)
	}
	return stateRoot
}

func (evm *EthrexVM) Stats() []any {
	return evm.stats.Stats()
}
