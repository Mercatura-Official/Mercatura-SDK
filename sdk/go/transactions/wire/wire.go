// SPDX-License-Identifier: MIT
// Package wire implements exact bounded transaction containers without native dependencies.
package wire

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/jsonvalue"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// MaxRawBytes leaves room for hexadecimal encoding within ordinary RPC limits.
const MaxRawBytes = 8388608

func bad() error     { return failure.New(sdk.INVALID_TRANSACTION) }
func limited() error { return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED) }

// Compact encodes canonical unsigned64 CompactSize without monetary conversion.
func Compact(n uint64) []byte {
	var out [9]byte
	switch {
	case n < 253:
		return []byte{byte(n)}
	case n <= 65535:
		out[0] = 253
		binary.LittleEndian.PutUint16(out[1:], uint16(n))
		return bytes.Clone(out[:3])
	case n <= 4294967295:
		out[0] = 254
		binary.LittleEndian.PutUint32(out[1:], uint32(n))
		return bytes.Clone(out[:5])
	default:
		out[0] = 255
		binary.LittleEndian.PutUint64(out[1:], n)
		return bytes.Clone(out[:])
	}
}
func Vector(raw []byte) ([]byte, error) {
	if len(raw) > MaxRawBytes {
		return nil, limited()
	}
	return append(Compact(uint64(len(raw))), raw...), nil
}
func digest(raw []byte) Hash256 {
	sum := sha256.Sum256(raw)
	sum = sha256.Sum256(sum[:])
	var h Hash256
	for i := range 32 {
		h[i] = sum[31-i]
	}
	return h
}

type State string

const (
	Draft                      State = "DRAFT"
	Funded                     State = "FUNDED"
	Signed                     State = "SIGNED"
	LocallyValidated           State = "LOCALLY_VALIDATED"
	BroadcastSubmitted         State = "BROADCAST_SUBMITTED"
	MempoolObserved            State = "MEMPOOL_OBSERVED"
	Confirmed                  State = "CONFIRMED"
	ConfirmationRequirementMet State = "CONFIRMATION_REQUIREMENT_MET"
	Rejected                   State = "REJECTED"
	Ambiguous                  State = "AMBIGUOUS"
	Conflicted                 State = "CONFLICTED"
	Replaced                   State = "REPLACED"
	Evicted                    State = "EVICTED"
	Reorganized                State = "REORGANIZED"
	Unknown                    State = "UNKNOWN"
)

// Input owns copied script and witness data. Coinbase is derived from the null
// outpoint rather than caller-declared spendability. Zero is an ordinary zero-hash
// output identity, never evidence of ownership or an authorization.
type Input struct {
	outpoint Outpoint
	sequence uint32
	script   []byte
	witness  [][]byte
	coinbase bool
}

func NewInput(point Outpoint, sequence uint32, script []byte, witness [][]byte) (Input, error) {
	if len(script) > MaxRawBytes || len(witness) > 100000 {
		return Input{}, limited()
	}
	charged := len(script) + len(witness)
	for _, v := range witness {
		if len(v) > MaxRawBytes-charged {
			return Input{}, limited()
		}
		charged += len(v)
	}
	i := Input{outpoint: point, sequence: sequence, script: bytes.Clone(script), witness: make([][]byte, len(witness)), coinbase: point.Transaction == (TransactionID{}) && point.Index == 4294967295}
	for n, v := range witness {
		i.witness[n] = bytes.Clone(v)
	}
	return i, nil
}
func (i Input) Outpoint() Outpoint { return i.outpoint }
func (i Input) Sequence() uint32   { return i.sequence }
func (i Input) ScriptSig() []byte  { return bytes.Clone(i.script) }
func (i Input) Witness() [][]byte {
	v := make([][]byte, len(i.witness))
	for n, b := range i.witness {
		v[n] = bytes.Clone(b)
	}
	return v
}
func (i Input) Coinbase() bool { return i.coinbase }
func (i Input) RPC() map[string]any {
	return map[string]any{"txid": i.outpoint.Transaction.String(), "vout": i.outpoint.Index, "sequence": i.sequence}
}
func (i Input) EqualIdentity(other Input) bool {
	return i.outpoint == other.outpoint && i.sequence == other.sequence
}

// Recipient is an explicit nonzero payment destination, preserving every entry's
// ordering even when multiple entries share the same address.
type Recipient struct {
	address addresses.Address
	amount  amounts.Amount
}

func NewRecipient(address addresses.Address, amount amounts.Amount) (Recipient, error) {
	if !address.Valid() || amount.Units() == 0 {
		return Recipient{}, bad()
	}
	return Recipient{address, amount}, nil
}
func (r Recipient) Address() addresses.Address { return r.address }
func (r Recipient) Amount() amounts.Amount     { return r.amount }

// Output preserves authoritative index, amount and locking script independently
// of whether its destination is recognized. Zero amounts are valid observations.
type Output struct {
	index  uint32
	amount amounts.Amount
	script []byte
}

func NewOutput(index uint32, amount amounts.Amount, script []byte) (Output, error) {
	if len(script) > MaxRawBytes {
		return Output{}, limited()
	}
	return Output{index, amount, bytes.Clone(script)}, nil
}
func (o Output) Index() uint32          { return o.index }
func (o Output) Amount() amounts.Amount { return o.amount }
func (o Output) Script() []byte         { return bytes.Clone(o.script) }
func (o Output) Equal(other Output) bool {
	return o.index == other.index && o.amount == other.amount && bytes.Equal(o.script, other.script)
}

// SpentOutput records explicitly supplied previous-output evidence, not a current
// unspent claim. An absent tip remains absent; it is never fabricated as genesis.
type SpentOutput struct {
	outpoint Outpoint
	amount   amounts.Amount
	script   []byte
	tip      *BlockHash
}

func NewSpentOutput(point Outpoint, amount amounts.Amount, script []byte, tip *BlockHash) (SpentOutput, error) {
	if len(script) > MaxRawBytes {
		return SpentOutput{}, limited()
	}
	s := SpentOutput{outpoint: point, amount: amount, script: bytes.Clone(script)}
	if tip != nil {
		h := *tip
		s.tip = &h
	}
	return s, nil
}
func (s SpentOutput) Outpoint() Outpoint     { return s.outpoint }
func (s SpentOutput) Amount() amounts.Amount { return s.amount }
func (s SpentOutput) Script() []byte         { return bytes.Clone(s.script) }
func (s SpentOutput) ObservedTip() *BlockHash {
	if s.tip == nil {
		return nil
	}
	h := *s.tip
	return &h
}

// Transaction is an immutable parsed wire container. Container validity is not
// cryptographic, consensus, mempool or financial validation. Zero is invalid.
type Transaction struct {
	txid              TransactionID
	wtxid             WitnessTransactionID
	version, locktime uint32
	inputs            []Input
	outputs           []Output
	metrics           amounts.FeeSize
	raw               []byte
	additional        map[string]any
}

func (t Transaction) Valid() bool                     { return len(t.outputs) > 0 && len(t.raw) > 0 }
func (t Transaction) DraftOnly() bool                 { return t.Valid() && len(t.inputs) == 0 }
func (t Transaction) ID() TransactionID               { return t.txid }
func (t Transaction) WitnessID() WitnessTransactionID { return t.wtxid }
func (t Transaction) Version() uint32                 { return t.version }
func (t Transaction) Locktime() uint32                { return t.locktime }
func (t Transaction) Inputs() []Input                 { return append([]Input(nil), t.inputs...) }
func (t Transaction) Outputs() []Output               { return append([]Output(nil), t.outputs...) }

// Metrics retains conventional diagnostic weight. Full-byte policy weight is
// separate; verification cost remains unknown until independently established.
func (t Transaction) Metrics() amounts.FeeSize           { return t.metrics }
func (t Transaction) PolicyWeight() int64                { return 4 * int64(len(t.raw)) }
func (t Transaction) VerificationCost() rpc.Field[int64] { return rpc.Field[int64]{} }
func (t Transaction) Raw() []byte                        { return bytes.Clone(t.raw) }
func (t Transaction) Hex() string                        { return hex.EncodeToString(t.raw) }
func (t Transaction) String() string                     { return "Transaction([WIRE CONTENTS REDACTED])" }
func (t Transaction) GoString() string                   { return t.String() }

// Limits bounds one parse/serialization operation, never lifetime history.
// Its zero fields select ordinary400000bytes/1000inputs/1000outputs.
type Limits struct{ MaximumBytes, MaximumInputs, MaximumOutputs int }

func (l Limits) normalized() (Limits, error) {
	if l.MaximumBytes == 0 {
		l.MaximumBytes = 400000
	}
	if l.MaximumInputs == 0 {
		l.MaximumInputs = 1000
	}
	if l.MaximumOutputs == 0 {
		l.MaximumOutputs = 1000
	}
	if l.MaximumBytes < 1 || l.MaximumBytes > MaxRawBytes || l.MaximumInputs < 1 || l.MaximumInputs > 100000 || l.MaximumOutputs < 1 || l.MaximumOutputs > 100000 {
		return l, bad()
	}
	return l, nil
}

// WireReader owns a copy and rejects truncated or noncanonical encodings.
type Reader struct {
	data     []byte
	position int
}

func NewReader(raw []byte, maximum int) (*Reader, error) {
	if maximum < 0 || maximum > MaxRawBytes || len(raw) > maximum {
		return nil, limited()
	}
	return &Reader{data: bytes.Clone(raw)}, nil
}
func (r *Reader) Position() int  { return r.position }
func (r *Reader) Remaining() int { return len(r.data) - r.position }
func (r *Reader) Take(count int) ([]byte, error) {
	if count < 0 || count > r.Remaining() {
		return nil, bad()
	}
	start := r.position
	r.position += count
	return bytes.Clone(r.data[start:r.position]), nil
}
func (r *Reader) Integer(size int) (uint64, error) {
	if size != 1 && size != 2 && size != 4 && size != 8 {
		return 0, bad()
	}
	raw, e := r.Take(size)
	if e != nil {
		return 0, e
	}
	var n uint64
	for i := size - 1; i >= 0; i-- {
		n = n<<8 | uint64(raw[i])
	}
	return n, nil
}
func (r *Reader) Compact(maximum uint64) (uint64, error) {
	first, e := r.Integer(1)
	if e != nil {
		return 0, e
	}
	value := first
	if first >= 253 {
		size := 2
		if first == 254 {
			size = 4
		} else if first == 255 {
			size = 8
		}
		value, e = r.Integer(size)
		if e != nil {
			return 0, e
		}
		minimum := uint64(253)
		if first == 254 {
			minimum = 65536
		} else if first == 255 {
			minimum = 4294967296
		}
		if value < minimum {
			return 0, bad()
		}
	}
	if value > maximum {
		return 0, limited()
	}
	return value, nil
}
func (r *Reader) Blob(maximum int) ([]byte, error) {
	if maximum < 0 || maximum > MaxRawBytes {
		return nil, bad()
	}
	n, e := r.Compact(uint64(maximum))
	if e != nil {
		return nil, e
	}
	return r.Take(int(n))
}
func Encode(version uint32, inputs []Input, outputs []Output, locktime uint32, witnesses [][][]byte, maximum int) ([]byte, []byte, error) {
	if maximum < 1 || maximum > MaxRawBytes || len(inputs) > 100000 || len(outputs) < 1 || len(outputs) > 100000 {
		return nil, nil, limited()
	}
	if witnesses == nil {
		witnesses = make([][][]byte, len(inputs))
		for i, v := range inputs {
			witnesses[i] = v.witness
		}
	}
	if len(witnesses) != len(inputs) {
		return nil, nil, bad()
	}
	present := false
	for _, w := range witnesses {
		present = present || len(w) > 0
	}
	projected := 8 + len(Compact(uint64(len(inputs)))) + len(Compact(uint64(len(outputs))))
	if present {
		projected += 2
	}
	seen := map[Outpoint]bool{}
	for _, input := range inputs {
		if seen[input.outpoint] {
			return nil, nil, failure.New(sdk.DUPLICATE_INPUT)
		}
		seen[input.outpoint] = true
		projected += 40 + len(Compact(uint64(len(input.script)))) + len(input.script)
		if projected > maximum {
			return nil, nil, limited()
		}
	}
	var total amounts.Amount
	for i, output := range outputs {
		if output.index != uint32(i) {
			return nil, nil, bad()
		}
		var e error
		total, e = total.Add(output.amount)
		if e != nil {
			return nil, nil, e
		}
		projected += 8 + len(Compact(uint64(len(output.script)))) + len(output.script)
		if projected > maximum {
			return nil, nil, limited()
		}
	}
	if present {
		for _, stack := range witnesses {
			if len(stack) > 100000 {
				return nil, nil, limited()
			}
			projected += len(Compact(uint64(len(stack)))) + len(stack)
			if projected > maximum {
				return nil, nil, limited()
			}
			for _, v := range stack {
				projected += len(Compact(uint64(len(v)))) - 1 + len(v)
				if projected > maximum {
					return nil, nil, limited()
				}
			}
		}
	}
	body := make([]byte, 0, projected)
	body = append(body, Compact(uint64(len(inputs)))...)
	appendU32 := func(b []byte, n uint32) []byte {
		var raw [4]byte
		binary.LittleEndian.PutUint32(raw[:], n)
		return append(b, raw[:]...)
	}
	for _, input := range inputs {
		body = append(body, input.outpoint.Transaction.WireBytes()...)
		body = appendU32(body, input.outpoint.Index)
		v, _ := Vector(input.script)
		body = append(body, v...)
		body = appendU32(body, input.sequence)
	}
	body = append(body, Compact(uint64(len(outputs)))...)
	for _, output := range outputs {
		var units [8]byte
		binary.LittleEndian.PutUint64(units[:], uint64(output.amount.Units()))
		body = append(body, units[:]...)
		v, _ := Vector(output.script)
		body = append(body, v...)
	}
	stripped := appendU32(nil, version)
	stripped = append(stripped, body...)
	stripped = appendU32(stripped, locktime)
	if !present {
		if len(stripped) != projected {
			return nil, nil, bad()
		}
		return stripped, bytes.Clone(stripped), nil
	}
	full := appendU32(nil, version)
	full = append(full, 0, 1)
	full = append(full, body...)
	for _, stack := range witnesses {
		full = append(full, Compact(uint64(len(stack)))...)
		for _, v := range stack {
			part, _ := Vector(v)
			full = append(full, part...)
		}
	}
	full = appendU32(full, locktime)
	if len(full) != projected {
		return nil, nil, bad()
	}
	return full, stripped, nil
}
func Decode(raw []byte, limits Limits) (Transaction, error) {
	l, e := limits.normalized()
	if e != nil {
		return Transaction{}, e
	}
	if len(raw) > l.MaximumBytes {
		return Transaction{}, limited()
	}
	reader, e := NewReader(raw, l.MaximumBytes)
	if e != nil {
		return Transaction{}, e
	}
	version, e := reader.Integer(4)
	if e != nil {
		return Transaction{}, e
	}
	count, e := reader.Compact(uint64(l.MaximumInputs))
	if e != nil {
		return Transaction{}, e
	}
	witness := false
	if count == 0 {
		flag, e := reader.Integer(1)
		if e != nil || flag != 1 {
			return Transaction{}, bad()
		}
		witness = true
		count, e = reader.Compact(uint64(l.MaximumInputs))
		if e != nil {
			return Transaction{}, e
		}
	}
	if count == 0 {
		return Transaction{}, bad()
	}
	inputs := make([]Input, 0, int(count))
	seen := map[Outpoint]bool{}
	for range int(count) {
		hash, e := reader.Take(32)
		if e != nil {
			return Transaction{}, e
		}
		var txid TransactionID
		for i := range 32 {
			txid[i] = hash[31-i]
		}
		index, e := reader.Integer(4)
		if e != nil {
			return Transaction{}, e
		}
		script, e := reader.Blob(l.MaximumBytes)
		if e != nil {
			return Transaction{}, e
		}
		sequence, e := reader.Integer(4)
		if e != nil {
			return Transaction{}, e
		}
		point := Outpoint{Transaction: txid, Index: uint32(index)}
		if seen[point] {
			return Transaction{}, failure.New(sdk.DUPLICATE_INPUT)
		}
		seen[point] = true
		input, e := NewInput(point, uint32(sequence), script, nil)
		if e != nil {
			return Transaction{}, e
		}
		inputs = append(inputs, input)
	}
	number, e := reader.Compact(uint64(l.MaximumOutputs))
	if e != nil {
		return Transaction{}, e
	}
	if number == 0 {
		return Transaction{}, bad()
	}
	outputs := make([]Output, 0, int(number))
	var total amounts.Amount
	for index := range int(number) {
		units, e := reader.Integer(8)
		if e != nil || units > uint64(amounts.MaxMoney) {
			return Transaction{}, bad()
		}
		amount, _ := amounts.New(int64(units))
		total, e = total.Add(amount)
		if e != nil {
			return Transaction{}, e
		}
		script, e := reader.Blob(l.MaximumBytes)
		if e != nil {
			return Transaction{}, e
		}
		output, e := NewOutput(uint32(index), amount, script)
		if e != nil {
			return Transaction{}, e
		}
		outputs = append(outputs, output)
	}
	if witness {
		present := false
		for index := range inputs {
			n, e := reader.Compact(100000)
			if e != nil {
				return Transaction{}, e
			}
			stack := make([][]byte, 0, int(n))
			for range int(n) {
				part, e := reader.Blob(l.MaximumBytes)
				if e != nil {
					return Transaction{}, e
				}
				stack = append(stack, part)
			}
			present = present || len(stack) > 0
			input, e := NewInput(inputs[index].outpoint, inputs[index].sequence, inputs[index].script, stack)
			if e != nil {
				return Transaction{}, e
			}
			inputs[index] = input
		}
		if !present {
			return Transaction{}, bad()
		}
	}
	locktime, e := reader.Integer(4)
	if e != nil || reader.Remaining() != 0 {
		return Transaction{}, bad()
	}
	full, stripped, e := Encode(uint32(version), inputs, outputs, uint32(locktime), nil, l.MaximumBytes)
	if e != nil {
		return Transaction{}, e
	}
	if !bytes.Equal(full, raw) {
		return Transaction{}, bad()
	}
	metrics, _ := amounts.NewFeeSize(int64(len(raw)), int64(len(stripped)), 0, 20)
	return Transaction{txid: TransactionID(digest(stripped)), wtxid: WitnessTransactionID(digest(raw)), version: uint32(version), locktime: uint32(locktime), inputs: inputs, outputs: outputs, metrics: metrics, raw: bytes.Clone(raw), additional: map[string]any{}}, nil
}
func Serialize(transaction Transaction, witnesses [][][]byte, maximum int) ([]byte, error) {
	if !transaction.Valid() {
		return nil, bad()
	}
	if maximum == 0 {
		maximum = MaxRawBytes
	}
	raw, _, e := Encode(transaction.version, transaction.inputs, transaction.outputs, transaction.locktime, witnesses, maximum)
	return raw, e
}

// Unsigned preserves ordered recipient entries, including repeated destinations.
// It performs no signing, reservation or financial operation.
func Unsigned(params network.Parameters, inputs []Input, recipients []Recipient, locktime uint32) (Transaction, error) {
	if !params.Valid() || len(inputs) > 1000 || len(recipients) < 1 || len(recipients) > 1000 {
		return Transaction{}, bad()
	}
	for _, input := range inputs {
		if input.coinbase || len(input.script) > 0 || len(input.witness) > 0 {
			return Transaction{}, bad()
		}
	}
	outputs := make([]Output, len(recipients))
	for i, r := range recipients {
		if !r.address.Valid() || !r.address.Network().Equal(params) || r.amount.Units() == 0 {
			return Transaction{}, failure.New(sdk.NETWORK_MISMATCH)
		}
		output, e := NewOutput(uint32(i), r.amount, r.address.ScriptPubKey())
		if e != nil {
			return Transaction{}, e
		}
		outputs[i] = output
	}
	raw, stripped, e := Encode(2, inputs, outputs, locktime, nil, MaxRawBytes)
	if e != nil {
		return Transaction{}, e
	}
	if len(inputs) == 0 {
		metrics, _ := amounts.NewFeeSize(int64(len(raw)), int64(len(stripped)), 0, 20)
		return Transaction{txid: TransactionID(digest(stripped)), wtxid: WitnessTransactionID(digest(raw)), version: 2, locktime: locktime, inputs: []Input{}, outputs: outputs, metrics: metrics, raw: raw, additional: map[string]any{}}, nil
	}
	return Decode(raw, Limits{MaximumBytes: MaxRawBytes, MaximumInputs: 1000, MaximumOutputs: 1000})
}

// FromRPC correlates every Core field with independently parsed canonical bytes.
func FromRPC(value any, raw []byte) (Transaction, error) {
	o, e := rpc.Object(value)
	if e != nil {
		return Transaction{}, e
	}
	vinsForDraft, e := rpc.ArrayField(o, "vin")
	if e != nil {
		return Transaction{}, e
	}
	var tx Transaction
	if len(vinsForDraft) == 0 {
		tx, e = draftFromRPC(o, raw)
	} else {
		tx, e = Decode(raw, Limits{MaximumBytes: MaxRawBytes, MaximumInputs: 100000, MaximumOutputs: 100000})
	}
	if e != nil {
		return Transaction{}, e
	}
	o, e = rpc.Object(value)
	if e != nil {
		return Transaction{}, e
	}
	getHash := func(name string) (Hash256, error) { return rpc.HashIdentifier(o[name]) }
	h, e := getHash("txid")
	if e != nil || h != Hash256(tx.txid) {
		return Transaction{}, failure.New(sdk.INVALID_HASH)
	}
	h, e = getHash("hash")
	if e != nil || h != Hash256(tx.wtxid) {
		return Transaction{}, failure.New(sdk.INVALID_HASH)
	}
	for name, want := range map[string]int64{"version": int64(tx.version), "locktime": int64(tx.locktime), "size": int64(len(raw)), "vsize": int64(len(raw)), "weight": tx.metrics.Weight()} {
		n, e := rpc.IntegerField(o, name)
		if e != nil || n != want {
			return Transaction{}, bad()
		}
	}
	vins, e := rpc.ArrayField(o, "vin")
	if e != nil || len(vins) != len(tx.inputs) {
		return Transaction{}, bad()
	}
	vouts, e := rpc.ArrayField(o, "vout")
	if e != nil || len(vouts) != len(tx.outputs) {
		return Transaction{}, bad()
	}
	for index, v := range vins {
		input := tx.inputs[index]
		o, e := rpc.Object(v)
		if e != nil {
			return Transaction{}, e
		}
		sequence, e := rpc.UnsignedField(o, "sequence")
		if e != nil || sequence != uint64(input.sequence) {
			return Transaction{}, bad()
		}
		var script []byte
		if coinbase, ok := o["coinbase"]; ok {
			if !input.coinbase {
				return Transaction{}, bad()
			}
			script, e = rpc.HexBytes(coinbase, MaxRawBytes)
		} else {
			if input.coinbase {
				return Transaction{}, bad()
			}
			h, e := rpc.HashIdentifier(o["txid"])
			if e != nil || h != Hash256(input.outpoint.Transaction) {
				return Transaction{}, bad()
			}
			n, e := rpc.UnsignedField(o, "vout")
			if e != nil || n != uint64(input.outpoint.Index) {
				return Transaction{}, bad()
			}
			s, e := rpc.Object(o["scriptSig"])
			if e != nil {
				return Transaction{}, e
			}
			script, e = rpc.HexBytes(s["hex"], MaxRawBytes)
		}
		if e != nil || !bytes.Equal(script, input.script) {
			return Transaction{}, bad()
		}
		witness := []any{}
		if _, ok := o["txinwitness"]; ok {
			witness, e = rpc.ArrayField(o, "txinwitness")
			if e != nil {
				return Transaction{}, e
			}
		}
		if len(witness) != len(input.witness) {
			return Transaction{}, bad()
		}
		for n, v := range witness {
			part, e := rpc.HexBytes(v, MaxRawBytes)
			if e != nil || !bytes.Equal(part, input.witness[n]) {
				return Transaction{}, bad()
			}
		}
	}
	for index, v := range vouts {
		o, e := rpc.Object(v)
		if e != nil {
			return Transaction{}, e
		}
		n, e := rpc.UnsignedField(o, "n")
		if e != nil || n != uint64(index) {
			return Transaction{}, bad()
		}
		value, e := rpc.FieldValue(o, "value")
		if e != nil {
			return Transaction{}, e
		}
		token, e := rpcNumber(value)
		if e != nil {
			return Transaction{}, e
		}
		amount, e := amounts.FromRPC(token)
		if e != nil || amount != tx.outputs[index].amount {
			return Transaction{}, bad()
		}
		script, e := rpc.Object(o["scriptPubKey"])
		if e != nil {
			return Transaction{}, e
		}
		part, e := rpc.HexBytes(script["hex"], MaxRawBytes)
		if e != nil || !bytes.Equal(part, tx.outputs[index].script) {
			return Transaction{}, bad()
		}
	}
	tx.additional = jsonvalue.Copy(o).(map[string]any)
	return tx, nil
}
func rpcNumber(value any) (string, error) {
	switch v := value.(type) {
	case json.Number:
		return v.String(), nil
	case string:
		return v, nil
	}
	return "", failure.New(sdk.INVALID_AMOUNT)
}

func draftFromRPC(o map[string]any, raw []byte) (Transaction, error) {
	version, e := rpc.UnsignedField(o, "version")
	if e != nil || version > 4294967295 {
		return Transaction{}, bad()
	}
	locktime, e := rpc.UnsignedField(o, "locktime")
	if e != nil || locktime > 4294967295 {
		return Transaction{}, bad()
	}
	rows, e := rpc.ArrayField(o, "vout")
	if e != nil || len(rows) < 1 || len(rows) > 100000 {
		return Transaction{}, bad()
	}
	outputs := make([]Output, len(rows))
	for i, row := range rows {
		number, e := rpc.UnsignedField(row, "n")
		if e != nil || number != uint64(i) {
			return Transaction{}, bad()
		}
		v, e := rpc.FieldValue(row, "value")
		if e != nil {
			return Transaction{}, e
		}
		token, e := rpcNumber(v)
		if e != nil {
			return Transaction{}, e
		}
		amount, e := amounts.FromRPC(token)
		if e != nil {
			return Transaction{}, e
		}
		scriptValue, e := rpc.FieldValue(row, "scriptPubKey")
		if e != nil {
			return Transaction{}, e
		}
		script, e := rpc.Object(scriptValue)
		if e != nil {
			return Transaction{}, e
		}
		bytes, e := rpc.HexBytes(script["hex"], MaxRawBytes)
		if e != nil {
			return Transaction{}, e
		}
		outputs[i], e = NewOutput(uint32(i), amount, bytes)
		if e != nil {
			return Transaction{}, e
		}
	}
	full, stripped, e := Encode(uint32(version), nil, outputs, uint32(locktime), nil, MaxRawBytes)
	if e != nil || !bytes.Equal(raw, full) {
		return Transaction{}, bad()
	}
	metrics, _ := amounts.NewFeeSize(int64(len(full)), int64(len(stripped)), 0, 20)
	return Transaction{txid: TransactionID(digest(stripped)), wtxid: WitnessTransactionID(digest(full)), version: uint32(version), locktime: uint32(locktime), inputs: []Input{}, outputs: outputs, metrics: metrics, raw: bytes.Clone(full)}, nil
}
func (t Transaction) AdditionalFields() map[string]any {
	if t.additional == nil {
		return nil
	}
	return jsonvalue.Copy(t.additional).(map[string]any)
}
