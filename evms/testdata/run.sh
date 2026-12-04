#!/bin/bash
evm=$GETH_BIN      # "/home/martin/workspace/evm"
nethtest=$NETH_BIN #"/home/martin/workspace/nethtest"
besuvm=$BESU_BIN   #"/home/martin/workspace/besu-vm"
erigonvm=$ERIG_BIN #"/home/martin/workspace/erigon-evm"
nimbus=$NIMB_BIN   #"/home/martin/workspace/evmstate"
evmone=$EVMO_BIN   #"/home/martin/workspace/evmone-statetest"
revm=$RETH_BIN     #"/home/user/workspace/revme"
evm2=$EVM2_BIN     #"/home/user/workspace/evm2"
eels=$EELS_BIN
ethrex=$ETHREX_BIN # "/home/user/workspace/ethrex-evm"

### Geth

if [[ -n "$evm" ]]; then
    echo "geth"
    cd ./cases
    # The traces
    for i in *.json; do
	echo " tracing $i"
      #	$evm statetest --trace --trace.format=json --trace.nomemory  $i \
        $evm statetest --trace --trace.format=json --trace.nomemory=true --trace.noreturndata=true $i  \
         2>../traces/$i.geth.stderr.txt \
         1>../traces/$i.geth.stdout.txt
    done
    # And the stateroots, where we invoke the evm the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $evm statetest $i \
         2>../roots/$i.geth.stderr.txt \
         1>../roots/$i.geth.stdout.txt
    done
    cd ..
fi


### Nethermind

if [[ -n "$nethtest" ]]; then
    echo "nethermind"
    cd ./cases
    for i in *.json; do
	echo " tracing $i"
        $nethtest --memory --trace --stateTest --input $i \
         2>../traces/$i.nethermind.stderr.txt \
         1>../traces/$i.nethermind.stdout.txt
    done
    for i in *.json; do
	echo " testing $i"
        $nethtest --memory --neverTrace -s --stateTest --input $i \
         2>../roots/$i.nethermind.stderr.txt \
         1>../roots/$i.nethermind.stdout.txt
    done
    cd ..
fi


### Besu

if [[ -n "$besuvm" ]]; then
    echo "besu"
    cd ./cases
    for i in *.json; do
	echo " tracing $i"
        $besuvm --json --nomemory --notime state-test $i \
          2>../traces/$i.besu.stderr.txt \
          1>../traces/$i.besu.stdout.txt
    done
    for i in *.json; do
	echo " testing $i"
        $besuvm --nomemory --notime state-test --json-array $i \
         2>../roots/$i.besu.stderr.txt \
         1>../roots/$i.besu.stdout.txt
    done
    cd ..
fi

### Erigon

if [[ -n "$erigonvm" ]]; then
    echo "erigon"
    cd ./cases
    for i in *.json; do
	echo " tracing $i"
        $erigonvm  statetest --json --jsonout --nomemory --noreturndata $i \
         2>../traces/$i.erigon.stderr.txt \
         1>../traces/$i.erigon.stdout.txt
    done
    for i in *.json; do
	echo " testing $i"
        $erigonvm statetest --jsonout $i \
         2>../roots/$i.erigon.stderr.txt \
         1>../roots/$i.erigon.stdout.txt
    done
    cd ..
fi

# Nimbus
if [[ -n "$nimbus" ]]; then
    echo "nimbus"
    cd ./cases
    # The traces
    for i in *.json; do
	echo " tracing $i"
        $nimbus --json --nomemory --noreturndata --nostorage $i \
         2>../traces/$i.nimbus.stderr.txt \
         1>../traces/$i.nimbus.stdout.txt
    done
    # And the stateroots, where we invoke the evm the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $nimbus  $i \
         2>../roots/$i.nimbus.stderr.txt \
         1>../roots/$i.nimbus.stdout.txt
    done
    cd ..
fi

# evmone
if [[ -n "$evmone" ]]; then
    echo "evmone"
    cd ./cases
    # The traces
    for i in *.json; do
	echo " tracing $i"
        $evmone --trace $i \
         2>../traces/$i.evmone.stderr.txt
    done
    # And the stateroots, where we invoke the evm the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $evmone --trace-summary $i \
         2>../roots/$i.evmone.stderr.txt
    done
    cd ..
fi

# retun
if [[ -n "$revm" ]]; then
    echo "revm"
    cd ./cases
    # The traces
    for i in *.json; do
	echo " tracing $i"
        $revm statetest --json  $i \
         2>../traces/$i.revm.stderr.txt \
         1>/dev/null
    done
    # And the stateroots, where we invoke the evm the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $revm statetest --json-outcome $i \
         2>../roots/$i.revm.stderr.txt \
         1>/dev/null
    done
    cd ..
fi

# evm2
if [[ -n "$evm2" ]]; then
    echo "evm2"
    cd ./cases
    # The traces. evm2 emits the EIP-3155 trace on stdout.
    for i in *.json; do
	echo " tracing $i"
        $evm2 replay --json-traces $i \
         1>../traces/$i.evm2.stdout.txt \
         2>/dev/null
    done
    # And the stateroots, where we invoke evm2 the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $evm2 replay --json-output $i \
         1>../roots/$i.evm2.stdout.txt \
         2>/dev/null
    done
    cd ..
fi

# execution-specs
if [[ -n "$eels" ]]; then
    echo "eels"
    cd ./cases
    # The traces
    for i in *.json; do
	echo " tracing $i"
        $eels statetest --json --nomemory --noreturndata $i \
         2>../traces/$i.eels.stderr.txt \
         1>../traces/$i.eels.stdout.txt
    done
    # And the stateroots, where we invoke the evm the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $eels statetest $i \
         2>../roots/$i.eels.stderr.txt \
         1>../roots/$i.eels.stdout.txt
    done
    cd ..
fi

# ethrex
#
# ethrex runs only the Merge and later forks, so it cannot run the cases above.
# Its cases live in ./postmerge, traced by ethrex and by geth for comparison.
if [[ -n "$ethrex" ]]; then
    echo "ethrex"
    cd ./postmerge/cases
    for i in *.json; do
	echo " tracing $i"
        $ethrex statetest --trace --trace.format=json --trace.nomemory=true --trace.noreturndata=true $i \
         2>../traces/$i.ethrex.stderr.txt \
         1>../traces/$i.ethrex.stdout.txt
        if [[ -n "$evm" ]]; then
            $evm statetest --trace --trace.format=json --trace.nomemory=true --trace.noreturndata=true $i \
             2>../traces/$i.geth.stderr.txt \
             1>../traces/$i.geth.stdout.txt
        fi
    done
    # And the stateroots, where we invoke the evm the same way that
    # GetStateRoot does
    for i in *.json; do
	echo " testing $i"
        $ethrex statetest $i \
         2>../roots/$i.ethrex.stderr.txt \
         1>../roots/$i.ethrex.stdout.txt
    done
    cd ../..
fi
