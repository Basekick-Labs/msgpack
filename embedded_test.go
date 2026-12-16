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
