// Pure-Go iter package (Go 1.23–1.27 Seq / Seq2 iterator types).
package iter

type (
	Seq[V any]     func(yield func(V) bool)
	Seq2[K, V any] func(yield func(K, V) bool)
)
