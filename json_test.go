package collections

import (
	"encoding/json"
	"strconv"
	"testing"
)

func TestSetJSONRoundTrip(t *testing.T) {
	src := CollectSet(ints(4))
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var got Set[int]
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Len() != 4 || !got.IsSubset(src) {
		t.Fatalf("want %v, got %v from %s", src, got, data)
	}
}

func TestSetUnmarshalCollapsesDuplicatesAndReplaces(t *testing.T) {
	got := Set[int]{9: {}}
	if err := json.Unmarshal([]byte(`[1,1,2]`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Len() != 2 || !got.Has(1) || !got.Has(2) {
		t.Fatalf("want {1, 2}, got %v", got)
	}
}

func TestOrderedSetJSONKeepsOrder(t *testing.T) {
	src := CollectOrderedSet(Slice[string]{"c", "a", "b"}.Values())
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != `["c","a","b"]` {
		t.Fatalf("got %s", data)
	}
	var got OrderedSet[string]
	if err := json.Unmarshal([]byte(`["c","a","c","b"]`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"c", "a", "b"}; !slicesEqual(got.Native(), want) {
		t.Fatalf("want %v, got %v", want, got.Native())
	}
	if got.IndexOf("b") != 2 {
		t.Fatalf("the index must be rebuilt, IndexOf(b) = %d", got.IndexOf("b"))
	}
}

func TestOrderedMapJSONKeepsInsertionOrder(t *testing.T) {
	src := NewOrderedMap[string, int]()
	src.Put("zebra", 1)
	src.Put("apple", 2)
	src.Put("mango", 3)
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != `{"zebra":1,"apple":2,"mango":3}` {
		t.Fatalf("got %s", data)
	}

	var got OrderedMap[string, int]
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"zebra", "apple", "mango"}; !slicesEqual(got.Keys().Native(), want) {
		t.Fatalf("want %v, got %v", want, got.Keys().Native())
	}
	if v, _ := got.Get("apple"); v != 2 {
		t.Fatalf("want apple=2, got %d", v)
	}
}

func TestOrderedMapUnmarshalRepeatedKeyKeepsFirstPosition(t *testing.T) {
	var got OrderedMap[string, int]
	if err := json.Unmarshal([]byte(`{"a":1,"b":2,"a":3}`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []string{"a", "b"}; !slicesEqual(got.Keys().Native(), want) {
		t.Fatalf("want %v, got %v", want, got.Keys().Native())
	}
	if v, _ := got.Get("a"); v != 3 {
		t.Fatalf("the last value must win, got %d", v)
	}
}

func TestOrderedMapJSONIntegerAndTextKeys(t *testing.T) {
	ints := NewOrderedMap[int8, string]()
	ints.Put(-3, "x")
	ints.Put(7, "y")
	data, err := json.Marshal(ints)
	if err != nil || string(data) != `{"-3":"x","7":"y"}` {
		t.Fatalf("got %s, %v", data, err)
	}
	var back OrderedMap[int8, string]
	if err := json.Unmarshal(data, &back); err != nil || back.IndexOf(7) != 1 {
		t.Fatalf("round trip failed: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"300":"x"}`), &back); err == nil {
		t.Fatal("an out-of-range key must be an error")
	}

	texts := NewOrderedMap[textKey, int]()
	texts.Put(textKey(4), 1)
	data, err = json.Marshal(texts)
	if err != nil || string(data) != `{"k4":1}` {
		t.Fatalf("got %s, %v", data, err)
	}
	var backText OrderedMap[textKey, int]
	if err := json.Unmarshal(data, &backText); err != nil || !backText.Has(textKey(4)) {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestOrderedMapJSONRejectsUnsupportedKeys(t *testing.T) {
	m := NewOrderedMap[float64, int]()
	m.Put(1.5, 1)
	if _, err := json.Marshal(m); err == nil {
		t.Fatal("a float key must be an error")
	}
	var back OrderedMap[float64, int]
	if err := json.Unmarshal([]byte(`{"1.5":1}`), &back); err == nil {
		t.Fatal("a float key must be an error")
	}
}

func TestJSONEmptyAndNil(t *testing.T) {
	cases := []struct {
		name string
		v    any
		want string
	}{
		{"nil Set", Set[int](nil), `[]`},
		{"empty OrderedSet", NewOrderedSet[int](), `[]`},
		{"zero OrderedSet", &OrderedSet[int]{}, `[]`},
		{"nil OrderedSet", (*OrderedSet[int])(nil), `null`},
		{"empty OrderedMap", NewOrderedMap[string, int](), `{}`},
		{"nil OrderedMap", (*OrderedMap[string, int])(nil), `null`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data, err := json.Marshal(c.v)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(data) != c.want {
				t.Fatalf("want %s, got %s", c.want, data)
			}
		})
	}
}

func TestJSONNullLeavesTheValueAlone(t *testing.T) {
	m := NewOrderedMap[string, int]()
	m.Put("a", 1)
	if err := json.Unmarshal([]byte(`null`), m); err != nil || !m.Has("a") {
		t.Fatalf("null must be a no-op, got %v", err)
	}
	if err := json.Unmarshal([]byte(`[1]`), m); err == nil {
		t.Fatal("an array must not decode into an OrderedMap")
	}
}

// GroupByOrdered is the typical source of an OrderedMap in a response body.
func TestGroupByOrderedEncodesInFirstSeenOrder(t *testing.T) {
	groups := GroupByOrdered(Slice[int]{3, 1, 4, 2}.Values(), func(v int) string {
		if v%2 == 0 {
			return "even"
		}
		return "odd"
	})
	data, err := json.Marshal(groups)
	if err != nil || string(data) != `{"odd":[3,1],"even":[4,2]}` {
		t.Fatalf("got %s, %v", data, err)
	}
}

type textKey int

func (k textKey) MarshalText() ([]byte, error) {
	return []byte("k" + strconv.Itoa(int(k))), nil
}

func (k *textKey) UnmarshalText(text []byte) error {
	n, err := strconv.Atoi(string(text[1:]))
	*k = textKey(n)
	return err
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
