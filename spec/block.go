// Copyright © 2021 - 2025 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/attestantio/go-execution-client/types"
	"github.com/pkg/errors"
)

// Block is a struct that covers versioned blocks.
type Block struct {
	Fork      Fork
	Berlin    *BerlinBlock
	London    *LondonBlock
	Shanghai  *ShanghaiBlock
	Cancun    *CancunBlock
	Prague    *PragueBlock
	Amsterdam *AmsterdamBlock
}

// blockTypeJSON is a struct that helps us identify the block type.
type blockTypeJSON struct {
	// Present from London onwards.
	BaseFeePerGas string `json:"baseFeePerGas"`
	// Present from Shanghai onwards.
	Withdrawals []map[string]any `json:"withdrawals"`
	// Present from Cancun onwards.
	ParentBeaconBlockRoot string `json:"parentBeaconBlockRoot"`
	// Present from Prague onwards.
	RequestsHash string `json:"requestsHash"`
	// Present from Amsterdam onwards.
	BlockAccessListHash string `json:"blockAccessListHash"`
	SlotNumber          string `json:"slotNumber"`
}

// MarshalJSON marshals a typed transaction.
func (b *Block) MarshalJSON() ([]byte, error) {
	switch b.Fork {
	case ForkBerlin:
		return json.Marshal(b.Berlin)
	case ForkLondon:
		return json.Marshal(b.London)
	case ForkShanghai:
		return json.Marshal(b.Shanghai)
	case ForkCancun:
		return json.Marshal(b.Cancun)
	case ForkPrague:
		return json.Marshal(b.Prague)
	case ForkAmsterdam:
		return json.Marshal(b.Amsterdam)
	default:
		return nil, fmt.Errorf("unhandled block version %v", b.Fork)
	}
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *Block) UnmarshalJSON(input []byte) error {
	var data blockTypeJSON

	err := json.Unmarshal(input, &data)
	if err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	switch {
	case data.BlockAccessListHash != "" || data.SlotNumber != "":
		b.Fork = ForkAmsterdam
		b.Amsterdam = &AmsterdamBlock{} //nolint:exhaustruct_v5
		err = json.Unmarshal(input, b.Amsterdam)
	case data.RequestsHash != "":
		b.Fork = ForkPrague
		b.Prague = &PragueBlock{}
		err = json.Unmarshal(input, b.Prague)
	case data.ParentBeaconBlockRoot != "":
		b.Fork = ForkCancun
		b.Cancun = &CancunBlock{}
		err = json.Unmarshal(input, b.Cancun)
	case data.Withdrawals != nil:
		b.Fork = ForkShanghai
		b.Shanghai = &ShanghaiBlock{}
		err = json.Unmarshal(input, b.Shanghai)
	case len(data.BaseFeePerGas) > 0:
		b.Fork = ForkLondon
		b.London = &LondonBlock{}
		err = json.Unmarshal(input, b.London)
	default:
		b.Fork = ForkBerlin
		b.Berlin = &BerlinBlock{}
		err = json.Unmarshal(input, b.Berlin)
	}

	return err
}

// BaseFeePerGas returns the base fee per gas of the block.
// This value will be 0 if the block does not use base fee (e.g. pre-London).
func (b *Block) BaseFeePerGas() uint64 {
	switch b.Fork {
	case ForkBerlin:
		return 0
	case ForkLondon:
		return b.London.BaseFeePerGas
	case ForkShanghai:
		return b.Shanghai.BaseFeePerGas
	case ForkCancun:
		return b.Cancun.BaseFeePerGas
	case ForkPrague:
		return b.Prague.BaseFeePerGas
	case ForkAmsterdam:
		return b.Amsterdam.BaseFeePerGas
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Difficulty returns the difficulty of the block.
func (b *Block) Difficulty() uint64 {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Difficulty
	case ForkLondon:
		return b.London.Difficulty
	case ForkShanghai:
		return b.Shanghai.Difficulty
	case ForkCancun:
		return b.Cancun.Difficulty
	case ForkPrague:
		return b.Prague.Difficulty
	case ForkAmsterdam:
		return b.Amsterdam.Difficulty
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// ExtraData returns the extra data of the block.
func (b *Block) ExtraData() []byte {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.ExtraData
	case ForkLondon:
		return b.London.ExtraData
	case ForkShanghai:
		return b.Shanghai.ExtraData
	case ForkCancun:
		return b.Cancun.ExtraData
	case ForkPrague:
		return b.Prague.ExtraData
	case ForkAmsterdam:
		return b.Amsterdam.ExtraData
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// FeeRecipient returns the fee recipient of the block.
// This will return the miner for pre-paris blocks.
func (b *Block) FeeRecipient() types.Address {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Miner
	case ForkLondon:
		return b.London.Miner
	case ForkShanghai:
		return b.Shanghai.Miner
	case ForkCancun:
		return b.Cancun.Miner
	case ForkPrague:
		return b.Prague.Miner
	case ForkAmsterdam:
		return b.Amsterdam.Miner
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// GasLimit returns the gas limit of the block.
func (b *Block) GasLimit() uint32 {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.GasLimit
	case ForkLondon:
		return b.London.GasLimit
	case ForkShanghai:
		return b.Shanghai.GasLimit
	case ForkCancun:
		return b.Cancun.GasLimit
	case ForkPrague:
		return b.Prague.GasLimit
	case ForkAmsterdam:
		return b.Amsterdam.GasLimit
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// GasUsed returns the gas used of the block.
func (b *Block) GasUsed() uint32 {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.GasUsed
	case ForkLondon:
		return b.London.GasUsed
	case ForkShanghai:
		return b.Shanghai.GasUsed
	case ForkCancun:
		return b.Cancun.GasUsed
	case ForkPrague:
		return b.Prague.GasUsed
	case ForkAmsterdam:
		return b.Amsterdam.GasUsed
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Hash returns the hash of the block.
func (b *Block) Hash() types.Hash {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Hash
	case ForkLondon:
		return b.London.Hash
	case ForkShanghai:
		return b.Shanghai.Hash
	case ForkCancun:
		return b.Cancun.Hash
	case ForkPrague:
		return b.Prague.Hash
	case ForkAmsterdam:
		return b.Amsterdam.Hash
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// LogsBloom returns the logs bloom of the block.
func (b *Block) LogsBloom() []byte {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.LogsBloom
	case ForkLondon:
		return b.London.LogsBloom
	case ForkShanghai:
		return b.Shanghai.LogsBloom
	case ForkCancun:
		return b.Cancun.LogsBloom
	case ForkPrague:
		return b.Prague.LogsBloom
	case ForkAmsterdam:
		return b.Amsterdam.LogsBloom
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Miner returns the miner of the block.
// This will return fee recipient for post-london blocks.
func (b *Block) Miner() types.Address {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Miner
	case ForkLondon:
		return b.London.Miner
	case ForkShanghai:
		return b.Shanghai.Miner
	case ForkCancun:
		return b.Cancun.Miner
	case ForkPrague:
		return b.Prague.Miner
	case ForkAmsterdam:
		return b.Amsterdam.Miner
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// MixHash returns the mix hash of the block.
func (b *Block) MixHash() types.Hash {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.MixHash
	case ForkLondon:
		return b.London.MixHash
	case ForkShanghai:
		return b.Shanghai.MixHash
	case ForkCancun:
		return b.Cancun.MixHash
	case ForkPrague:
		return b.Prague.MixHash
	case ForkAmsterdam:
		return b.Amsterdam.MixHash
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Nonce returns the nonce of the block.
func (b *Block) Nonce() []byte {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Nonce
	case ForkLondon:
		return b.London.Nonce
	case ForkShanghai:
		return b.Shanghai.Nonce
	case ForkCancun:
		return b.Cancun.Nonce
	case ForkPrague:
		return b.Prague.Nonce
	case ForkAmsterdam:
		return b.Amsterdam.Nonce
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Number returns the number of the block.
func (b *Block) Number() uint32 {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Number
	case ForkLondon:
		return b.London.Number
	case ForkShanghai:
		return b.Shanghai.Number
	case ForkCancun:
		return b.Cancun.Number
	case ForkPrague:
		return b.Prague.Number
	case ForkAmsterdam:
		return b.Amsterdam.Number
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// ParentHash returns the parent hash of the block.
func (b *Block) ParentHash() types.Hash {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.ParentHash
	case ForkLondon:
		return b.London.ParentHash
	case ForkShanghai:
		return b.Shanghai.ParentHash
	case ForkCancun:
		return b.Cancun.ParentHash
	case ForkPrague:
		return b.Prague.ParentHash
	case ForkAmsterdam:
		return b.Amsterdam.ParentHash
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// ReceiptsRoot returns the receipts root of the block.
func (b *Block) ReceiptsRoot() types.Root {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.ReceiptsRoot
	case ForkLondon:
		return b.London.ReceiptsRoot
	case ForkShanghai:
		return b.Shanghai.ReceiptsRoot
	case ForkCancun:
		return b.Cancun.ReceiptsRoot
	case ForkPrague:
		return b.Prague.ReceiptsRoot
	case ForkAmsterdam:
		return b.Amsterdam.ReceiptsRoot
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// SHA3Uncles returns the SHA3 hash of the uncles of the block.
func (b *Block) SHA3Uncles() []byte {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.SHA3Uncles
	case ForkLondon:
		return b.London.SHA3Uncles
	case ForkShanghai:
		return b.Shanghai.SHA3Uncles
	case ForkCancun:
		return b.Cancun.SHA3Uncles
	case ForkPrague:
		return b.Prague.SHA3Uncles
	case ForkAmsterdam:
		return b.Amsterdam.SHA3Uncles
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Size returns the size of the block.
func (b *Block) Size() uint32 {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Size
	case ForkLondon:
		return b.London.Size
	case ForkShanghai:
		return b.Shanghai.Size
	case ForkCancun:
		return b.Cancun.Size
	case ForkPrague:
		return b.Prague.Size
	case ForkAmsterdam:
		return b.Amsterdam.Size
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// StateRoot returns the state root of the block.
func (b *Block) StateRoot() types.Root {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.StateRoot
	case ForkLondon:
		return b.London.StateRoot
	case ForkShanghai:
		return b.Shanghai.StateRoot
	case ForkCancun:
		return b.Cancun.StateRoot
	case ForkPrague:
		return b.Prague.StateRoot
	case ForkAmsterdam:
		return b.Amsterdam.StateRoot
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Timestamp returns the timestamp of the block.
func (b *Block) Timestamp() time.Time {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Timestamp
	case ForkLondon:
		return b.London.Timestamp
	case ForkShanghai:
		return b.Shanghai.Timestamp
	case ForkCancun:
		return b.Cancun.Timestamp
	case ForkPrague:
		return b.Prague.Timestamp
	case ForkAmsterdam:
		return b.Amsterdam.Timestamp
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// TotalDifficulty returns the total difficulty of the block.
func (b *Block) TotalDifficulty() *big.Int {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.TotalDifficulty
	case ForkLondon:
		return b.London.TotalDifficulty
	case ForkShanghai:
		return b.Shanghai.TotalDifficulty
	case ForkCancun:
		return b.Cancun.TotalDifficulty
	case ForkPrague:
		return b.Prague.TotalDifficulty
	case ForkAmsterdam:
		return b.Amsterdam.TotalDifficulty
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Transactions returns the transactions of the block.
func (b *Block) Transactions() []*Transaction {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Transactions
	case ForkLondon:
		return b.London.Transactions
	case ForkShanghai:
		return b.Shanghai.Transactions
	case ForkCancun:
		return b.Cancun.Transactions
	case ForkPrague:
		return b.Prague.Transactions
	case ForkAmsterdam:
		return b.Amsterdam.Transactions
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// TransactionsRoot returns the transactions root of the block.
func (b *Block) TransactionsRoot() types.Root {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.TransactionsRoot
	case ForkLondon:
		return b.London.TransactionsRoot
	case ForkShanghai:
		return b.Shanghai.TransactionsRoot
	case ForkCancun:
		return b.Cancun.TransactionsRoot
	case ForkPrague:
		return b.Prague.TransactionsRoot
	case ForkAmsterdam:
		return b.Amsterdam.TransactionsRoot
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Uncles returns the hashes of the uncles of the block.
func (b *Block) Uncles() []types.Hash {
	switch b.Fork {
	case ForkBerlin:
		return b.Berlin.Uncles
	case ForkLondon:
		return b.London.Uncles
	case ForkShanghai:
		return b.Shanghai.Uncles
	case ForkCancun:
		return b.Cancun.Uncles
	case ForkPrague:
		return b.Prague.Uncles
	case ForkAmsterdam:
		return b.Amsterdam.Uncles
	default:
		panic(fmt.Sprintf("unhandled block version %v", b.Fork))
	}
}

// Withdrawals returns the withdrawals of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) Withdrawals() ([]*Withdrawal, bool) {
	switch b.Fork {
	case ForkShanghai:
		return b.Shanghai.Withdrawals, true
	case ForkCancun:
		return b.Cancun.Withdrawals, true
	case ForkPrague:
		return b.Prague.Withdrawals, true
	case ForkAmsterdam:
		return b.Amsterdam.Withdrawals, true
	default:
		return nil, false
	}
}

// WithdrawalsRoot returns the withdrawals root of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) WithdrawalsRoot() (types.Root, bool) {
	switch b.Fork {
	case ForkShanghai:
		return b.Shanghai.WithdrawalsRoot, true
	case ForkCancun:
		return b.Cancun.WithdrawalsRoot, true
	case ForkPrague:
		return b.Prague.WithdrawalsRoot, true
	case ForkAmsterdam:
		return b.Amsterdam.WithdrawalsRoot, true
	default:
		return types.Root{}, false
	}
}

// ParentBeaconBlockRoot returns the parent beacon block root of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) ParentBeaconBlockRoot() (types.Root, bool) {
	switch b.Fork {
	case ForkCancun:
		return b.Cancun.ParentBeaconBlockRoot, true
	case ForkPrague:
		return b.Prague.ParentBeaconBlockRoot, true
	case ForkAmsterdam:
		return b.Amsterdam.ParentBeaconBlockRoot, true
	default:
		return types.Root{}, false
	}
}

// BlobGasUsed returns the blob gas used of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) BlobGasUsed() (uint64, bool) {
	switch b.Fork {
	case ForkCancun:
		return b.Cancun.BlobGasUsed, true
	case ForkPrague:
		return b.Prague.BlobGasUsed, true
	case ForkAmsterdam:
		return b.Amsterdam.BlobGasUsed, true
	default:
		return 0, false
	}
}

// ExcessBlobGas returns the excess blob gas of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) ExcessBlobGas() (uint64, bool) {
	switch b.Fork {
	case ForkCancun:
		return b.Cancun.ExcessBlobGas, true
	case ForkPrague:
		return b.Prague.ExcessBlobGas, true
	case ForkAmsterdam:
		return b.Amsterdam.ExcessBlobGas, true
	default:
		return 0, false
	}
}

// RequestsHash returns the requests hash of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) RequestsHash() (types.Hash, bool) {
	switch b.Fork {
	case ForkPrague:
		return b.Prague.RequestsHash, true
	case ForkAmsterdam:
		return b.Amsterdam.RequestsHash, true
	default:
		return types.Hash{}, false
	}
}

// BlockAccessListHash returns the block access list hash of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) BlockAccessListHash() (types.Hash, bool) {
	switch b.Fork {
	case ForkAmsterdam:
		return b.Amsterdam.BlockAccessListHash, true
	default:
		return types.Hash{}, false
	}
}

// SlotNumber returns the slot number of the block.
// This is not available in all forks, so also returns a presence flag.
func (b *Block) SlotNumber() (uint64, bool) {
	switch b.Fork {
	case ForkAmsterdam:
		return b.Amsterdam.SlotNumber, true
	default:
		return 0, false
	}
}

// String returns a string version of the structure.
func (b *Block) String() string {
	data, err := json.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(bytes.TrimSuffix(data, []byte("\n")))
}
