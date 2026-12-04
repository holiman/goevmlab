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
	"io"
	"os"
	"path/filepath"
	"testing"
)

// ethrex runs only the Merge and later forks, so it cannot run the reference
// cases in testdata/cases. Its cases are in testdata/postmerge, with outputs
// from ethrex and geth (see testdata/run.sh).
var postMergeRoots = map[string]string{
	"auth_state_gas_oog.json":                    "0x1e4fc2195325a98f98d30485972f4b6c564376687a91f0bde61988488825df49",
	"blobbasefee_amsterdam.json":                 "0x8b212e678906de8ec33dfcfdc7148be21c194411031dcbd3a918e68a381976f4",
	"call_oog_revert.json":                       "0x0987e0699926949da920fc4d1e2a929553e6d6da7ff7f6e2d1d8b581346411e8",
	"create_bounds.json":                         "0x6fe148f71cfbf607d02aade5639dea51ab2e7f60ef77ae9b4dc4614b4eb44503",
	"empty_transaction.json":                     "0x9e19dc3ba9dfa714b6ff892797f8e2513797e49f6ab25085bf6e973352ba2913",
	"failed_initcode_state_gas.json":             "0x701fffdba80ef4869592b74672db198bf867c18b1ba3dc3052c7a36c8acd516e",
	"precompiles.json":                           "0x03585a01bb6cc431852c21a97a15e3e74872c9cb0df462b2934662a4090a825d",
	"returndatacopy_after_revert_in_create.json": "0x77502cfa87cb0a9e36ae8a02f87c9c38dc1ca7bed5d19a517fd6e3b43176de43",
	"touch_empty_account_revert.json":            "0x60cfe5cec2a20c583d8d9d6314573f510e6dc4bbf12f9864f07800c34b07e026",
	"tx_gas_limit_cap_exceeded.json":             "0xf405c122bb06679c01ad38beb57027123caf2f48f41802798962b92065da00e3",
}

func postMergeCases(t *testing.T) []string {
	t.Helper()
	finfos, err := os.ReadDir(filepath.Join("testdata", "postmerge", "cases"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, finfo := range finfos {
		if _, ok := postMergeRoots[finfo.Name()]; !ok {
			t.Fatalf("Test error! A new case (%v) has been added, but the corresponding stateroot has not been added", finfo.Name())
		}
		names = append(names, finfo.Name())
	}
	return names
}

// TestEthrexOutput checks that ethrex's traces, read through its shims, equal
// geth's on the same tests.
func TestEthrexOutput(t *testing.T) {
	for _, name := range postMergeCases(t) {
		traces := filepath.Join("testdata", "postmerge", "traces", name)
		cases := []struct {
			vm     Evm
			stderr string
		}{
			{NewGethEVM("", "gethvm"), traces + ".geth.stderr.txt"},
			{NewEthrexVM("", "ethrexvm"), traces + ".ethrex.stderr.txt"},
			{NewEthrexBatchVM("", "ethrexba"), traces + ".ethrex.stderr.txt"},
		}
		var readers []io.Reader
		var vms []Evm
		for _, tc := range cases {
			rawOutput, err := os.Open(tc.stderr)
			if err != nil {
				t.Fatal(err)
			}
			parsedOutput := bytes.NewBuffer(nil)
			tc.vm.Copy(parsedOutput, rawOutput)
			rawOutput.Close()
			readers = append(readers, bytes.NewReader(parsedOutput.Bytes()))
			vms = append(vms, tc.vm)
		}
		if eq, _, data := CompareFiles(vms, readers); !eq {
			t.Log(data)
			t.Errorf("Expected equality, didn't get it, file: %v", name)
		}
	}
}

func TestStateRootEthrex(t *testing.T) {
	vm := NewEthrexVM("", "ethrex")
	for _, name := range postMergeCases(t) {
		roots := filepath.Join("testdata", "postmerge", "roots", name)
		stderr, _ := os.ReadFile(roots + ".ethrex.stderr.txt")
		stdout, _ := os.ReadFile(roots + ".ethrex.stdout.txt")
		have, err := vm.ParseStateRoot(append(stderr, stdout...))
		if err != nil {
			t.Errorf("%v: got error: %v", name, err)
		}
		if want := postMergeRoots[name]; have != want {
			t.Errorf("%v: have '%v' want '%v'", name, have, want)
		}
	}
}

// TestEthrexFromEnv runs the post-merge cases on the ethrex binary in
// ETHREX_BIN, single and batch mode, and on geth's in GETH_BIN when it is
// set, comparing traces and stateroots:
//
//	ETHREX_BIN=/path/to/ethrex-evm GETH_BIN=/path/to/evm go test -run TestEthrexFromEnv ./evms
func TestEthrexFromEnv(t *testing.T) {
	ethrex := os.Getenv("ETHREX_BIN")
	if ethrex == "" {
		t.Skip("ETHREX_BIN not set, skipping")
	}
	vms := []Evm{NewEthrexVM(ethrex, "ethrex"), NewEthrexBatchVM(ethrex, "ethrexbatch")}
	if geth := os.Getenv("GETH_BIN"); geth != "" {
		vms = append(vms, NewGethEVM(geth, "geth"))
	}
	t.Cleanup(func() {
		for _, vm := range vms {
			vm.Close()
		}
	})
	for _, name := range postMergeCases(t) {
		testfile := filepath.Join("testdata", "postmerge", "cases", name)
		var readers []io.Reader
		for _, vm := range vms {
			output := bytes.NewBuffer(nil)
			res, err := vm.RunStateTest(testfile, output, false)
			if err != nil {
				t.Fatalf("Execution (%q) failed: %v", res.Cmd, err)
			}
			readers = append(readers, output)
		}
		if equal, _, diff := CompareFiles(vms, readers); !equal {
			t.Log(diff)
			t.Errorf("Difference found: %v", name)
		}
		for _, vm := range vms {
			root, cmd, err := vm.GetStateRoot(testfile)
			if err != nil {
				t.Errorf("Execution (%q) failed: %v", cmd, err)
			}
			if want := postMergeRoots[name]; root != want {
				t.Errorf("%v: wrong root on %v, have %v, want %v", name, vm.Name(), root, want)
			}
		}
	}
}
