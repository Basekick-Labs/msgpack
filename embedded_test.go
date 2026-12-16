package msgpack_test

import (
	"testing"

	"github.com/Basekick-Labs/msgpack/v6"
	"github.com/stretchr/testify/require"
)

type embeddedInner struct{ A int }

type embeddingUnexported struct {
	embeddedInner
	X int
}

type embeddingUnexportedPtr struct {
	*embeddedInner
	X int
}

func TestDecodeEmbeddedUnexportedPtr(t *testing.T) {
	// The encoder writes {"A": nil, "X": 2} for a nil pointer.
	b, err := msgpack.Marshal(embeddingUnexportedPtr{X: 2})
	require.NoError(t, err)
	var out embeddingUnexportedPtr
	require.NoError(t, msgpack.Unmarshal(b, &out))
	require.Equal(t, embeddingUnexportedPtr{X: 2}, out)

	b, err = msgpack.Marshal(map[string]interface{}{"A": 1})
	require.NoError(t, err)
	out = embeddingUnexportedPtr{}
	require.EqualError(t, msgpack.Unmarshal(b, &out),
		"msgpack: cannot set embedded pointer to unexported struct: msgpack_test.embeddedInner")

	out = embeddingUnexportedPtr{embeddedInner: &embeddedInner{}}
	require.NoError(t, msgpack.Unmarshal(b, &out))
	require.Equal(t, 1, out.A)
}

func TestDecodeEmbeddedUnexported(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]interface{}
		out  interface{}
		want interface{}
	}{
		{
			name: "struct by name",
			in:   map[string]interface{}{"embeddedInner": map[string]interface{}{"A": 1}},
			out:  &embeddingUnexported{},
			want: &embeddingUnexported{embeddedInner: embeddedInner{A: 1}},
		},
		{
			name: "nil struct by name",
			in:   map[string]interface{}{"embeddedInner": nil},
			out:  &embeddingUnexported{embeddedInner: embeddedInner{A: 1}, X: 2},
			want: &embeddingUnexported{embeddedInner: embeddedInner{A: 1}, X: 2},
		},
		{
			name: "empty array struct by name",
			in:   map[string]interface{}{"embeddedInner": []interface{}{}},
			out:  &embeddingUnexported{},
			want: &embeddingUnexported{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := msgpack.Marshal(tt.in)
			require.NoError(t, err)
			require.NoError(t, msgpack.Unmarshal(b, tt.out))
			require.Equal(t, tt.want, tt.out)
		})
	}
}

type embeddedInt int

type embeddingUnexportedInt struct {
	embeddedInt
	X int
}

type embeddingUnexportedIntPtr struct {
	*embeddedInt
	X int
}

func TestDecodeEmbeddedUnexportedNonStruct(t *testing.T) {
	// The encoder writes the field under its type name.
	b, err := msgpack.Marshal(embeddingUnexportedInt{embeddedInt: 3, X: 1})
	require.NoError(t, err)

	var out embeddingUnexportedInt
	require.NoError(t, msgpack.Unmarshal(b, &out))
	require.Equal(t, embeddingUnexportedInt{X: 1}, out)

	var outPtr embeddingUnexportedIntPtr
	require.NoError(t, msgpack.Unmarshal(b, &outPtr))
	require.Equal(t, embeddingUnexportedIntPtr{X: 1}, outPtr)
}
