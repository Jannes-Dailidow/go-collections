package collections

import "iter"

type IterX[T any] func(yield func(T) bool) error

// Iter makes the stream rangeable. Every run stores its outcome in *err, nil
// included, so after a range it reports that range alone. A nil err discards it.
func (i IterX[T]) Iter(err *error) Iter[T] {
	return func(yield func(T) bool) {
		e := i(yield)
		if err != nil {
			*err = e
		}
	}
}

func (i IterX[T]) Seq(err *error) iter.Seq[T] {
	return iter.Seq[T](i.Iter(err))
}

// FromSeqErr is the counterpart of [FromSeq] for a stream that pairs every element
// with an error. The first non-nil error aborts the stream, and the value that came
// with it is dropped.
func FromSeqErr[T any](seq iter.Seq2[T, error]) IterX[T] {
	return func(yield func(T) bool) error {
		for t, err := range seq {
			if err != nil {
				return err
			}
			if !yield(t) {
				return nil
			}
		}
		return nil
	}
}

// SeqErr pairs every element with a nil error, and an abort with the zero value as
// one final pair. A consumer break ends the stream without one.
func (i IterX[T]) SeqErr() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		stopped := false
		err := i(func(t T) bool {
			if !yield(t, nil) {
				stopped = true
				return false
			}
			return true
		})
		if err != nil && !stopped {
			var zero T
			yield(zero, err)
		}
	}
}

func (i IterX[T]) Slice() (Slice[T], error) {
	var result Slice[T]
	err := i(func(t T) bool {
		result = append(result, t)
		return true
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (i IterX[T]) Native() ([]T, error) {
	result, err := i.Slice()
	return []T(result), err
}
