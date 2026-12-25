//go:build with_purego

package cronet

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestBidirectionalStreamPureGoHeaderABIAndHeapLifetime(t *testing.T) {
	word := unsafe.Sizeof(uintptr(0))
	if got, want := unsafe.Sizeof(bidirectionalStreamHeader{}), 2*word; got != want {
		t.Fatalf("header size = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(bidirectionalStreamHeader{}.key), uintptr(0); got != want {
		t.Fatalf("header key offset = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(bidirectionalStreamHeader{}.value), word; got != want {
		t.Fatalf("header value offset = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(bidirectionalStreamHeaderArray{}), 3*word; got != want {
		t.Fatalf("header array size = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(bidirectionalStreamHeaderArray{}.count), uintptr(0); got != want {
		t.Fatalf("header array count offset = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(bidirectionalStreamHeaderArray{}.capacity), word; got != want {
		t.Fatalf("header array capacity offset = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(bidirectionalStreamHeaderArray{}.headers), 2*word; got != want {
		t.Fatalf("header array headers offset = %d, want %d", got, want)
	}

	backing := newBidirectionalStreamStartBacking(2)
	key0Backing := append([]byte("x-test-a"), 0)
	value0Backing := append([]byte("value-a"), 0)
	key1Backing := append([]byte("x-test-b"), 0)
	value1Backing := append([]byte("value-b"), 0)
	backing.strings = append(backing.strings, key0Backing, value0Backing, key1Backing, value1Backing)
	backing.headers[0] = bidirectionalStreamHeader{
		key:   &key0Backing[0],
		value: &value0Backing[0],
	}
	backing.headers[1] = bidirectionalStreamHeader{
		key:   &key1Backing[0],
		value: &value1Backing[0],
	}
	backing.array = bidirectionalStreamHeaderArray{
		count:    2,
		capacity: 2,
		headers:  &backing.headers[0],
	}

	arrayPtr := unsafe.Pointer(&backing.array)
	headersPtr := unsafe.Pointer(&backing.headers[0])
	for i := 0; i < 100; i++ {
		runtime.GC()
		array := (*bidirectionalStreamHeaderArray)(arrayPtr)
		if array.count != 2 || array.capacity != 2 {
			t.Fatalf("header array after GC = %+v", *array)
		}
		if unsafe.Pointer(array.headers) != headersPtr {
			t.Fatalf("header pointer after GC = %#x, want %#x", array.headers, uintptr(headersPtr))
		}
		parsed := parseHeaderArray(array)
		if len(parsed) != 2 || parsed["x-test-a"] != "value-a" || parsed["x-test-b"] != "value-b" {
			t.Fatalf("headers after GC: %v", parsed)
		}
		headers := unsafe.Slice((*bidirectionalStreamHeader)(headersPtr), int(array.count))
		want := [][2][]byte{{key0Backing, value0Backing}, {key1Backing, value1Backing}}
		wantStrings := [][2]string{{"x-test-a\x00", "value-a\x00"}, {"x-test-b\x00", "value-b\x00"}}
		for index, pair := range want {
			if got := headers[index].key; got != &pair[0][0] {
				t.Fatalf("header %d key pointer = %#x, want %#x", index, got, uintptr(unsafe.Pointer(&pair[0][0])))
			}
			if got := headers[index].value; got != &pair[1][0] {
				t.Fatalf("header %d value pointer = %#x, want %#x", index, got, uintptr(unsafe.Pointer(&pair[1][0])))
			}
			if string(pair[0]) != wantStrings[index][0] {
				t.Fatalf("header %d key backing changed: %q", index, pair[0])
			}
			if string(pair[1]) != wantStrings[index][1] {
				t.Fatalf("header %d value backing changed: %q", index, pair[1])
			}
		}
	}
	runtime.KeepAlive(backing)
}
