// -*- Mode: Go; indent-tabs-mode: t -*-
//
// Copyright (C) 2020 IOTech Ltd
//
// SPDX-License-Identifier: Apache-2.0

package driver

func swap32BitDataBytes(dataBytes []byte, isByteSwap bool, isWordSwap bool) []byte {

	if !isByteSwap && !isWordSwap {
		return dataBytes
	}

	if len(dataBytes) < 4 {
		return dataBytes
	}

	var newDataBytes = make([]byte, len(dataBytes))

	if isByteSwap {
		newDataBytes[0] = dataBytes[1]
		newDataBytes[1] = dataBytes[0]
		newDataBytes[2] = dataBytes[3]
		newDataBytes[3] = dataBytes[2]
		// Copy new DataBytes to the original DataBytes which can combine the ByteSwap with the WordSwap operation.
		copy(dataBytes, newDataBytes)
	}
	if isWordSwap {
		newDataBytes[0] = dataBytes[2]
		newDataBytes[1] = dataBytes[3]
		newDataBytes[2] = dataBytes[0]
		newDataBytes[3] = dataBytes[1]
	}

	return newDataBytes
}

// swapStringDataBytes reorders the bytes of a string read from or written to registers.
// isByteSwap swaps the two bytes inside each 16-bit register, and isWordSwap swaps each
// pair of registers, the same way swap32BitDataBytes does for 32-bit values. A trailing
// register without a partner is left in place by the word swap.
func swapStringDataBytes(dataBytes []byte, isByteSwap bool, isWordSwap bool) []byte {
	if !isByteSwap && !isWordSwap {
		return dataBytes
	}

	newDataBytes := make([]byte, len(dataBytes))
	copy(newDataBytes, dataBytes)

	if isByteSwap {
		for i := 0; i+1 < len(newDataBytes); i += 2 {
			newDataBytes[i], newDataBytes[i+1] = newDataBytes[i+1], newDataBytes[i]
		}
	}
	if isWordSwap {
		for i := 0; i+3 < len(newDataBytes); i += 4 {
			newDataBytes[i], newDataBytes[i+2] = newDataBytes[i+2], newDataBytes[i]
			newDataBytes[i+1], newDataBytes[i+3] = newDataBytes[i+3], newDataBytes[i+1]
		}
	}

	return newDataBytes
}
