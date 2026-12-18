//go:build with_purego

package cronet

import (
	"runtime"
	"unsafe"

	"github.com/sagernet/cronet-go/internal/cronet"
)

func (e Engine) StreamEngine() StreamEngine {
	return StreamEngine{cronet.EngineGetStreamEngine(e.ptr)}
}

// CreateStream creates a new stream object that uses |engine| and |callback|.
func (e StreamEngine) CreateStream(callback BidirectionalStreamCallback) BidirectionalStream {
	if callback == nil {
		panic("nil bidirectional stream callback")
	}
	ptr := cronet.BidirectionalStreamCreate(e.ptr, 0, uintptr(unsafe.Pointer(&bsCallbackStructPurego)))
	bidirectionalStreamAccess.Lock()
	bidirectionalStreamMap[ptr] = &bidirectionalStreamEntry{callback: callback}
	bidirectionalStreamAccess.Unlock()
	return BidirectionalStream{ptr}
}

// Destroy destroys stream object. The destroy operation is asynchronous -
// callbacks may still be invoked after this returns. The stream is marked
// as destroyed and callbacks will silently return.
func (s BidirectionalStream) Destroy() bool {
	if !markBidirectionalStreamDestroyed(s.ptr) {
		return true
	}
	return cronet.BidirectionalStreamDestroy(s.ptr) == 0
}

// bidirectionalStreamStartBacking keeps the header array, header structs and
// their C strings in one heap object. PureGo passes their addresses through
// uintptr values, so the compiler cannot otherwise see that the native call
// needs stack objects to remain at fixed addresses while reflection and
// runtime.cgocall are running.
type bidirectionalStreamStartBacking struct {
	strings [][]byte
	headers []bidirectionalStreamHeader
	array   bidirectionalStreamHeaderArray
}

//go:noinline
func newBidirectionalStreamStartBacking(headerLen int) *bidirectionalStreamStartBacking {
	return &bidirectionalStreamStartBacking{
		headers: make([]bidirectionalStreamHeader, headerLen),
	}
}

// Start starts the stream by sending request to |url| using |method| and |headers|.
func (c BidirectionalStream) Start(method string, url string, headers map[string]string, priority int, endOfStream bool) bool {
	headerLen := len(headers)
	if headerLen > 0 {
		backing := newBidirectionalStreamStartBacking(headerLen)
		var index int
		for key, value := range headers {
			keyPtr, keyBacking := cronet.CString(key)
			valuePtr, valueBacking := cronet.CString(value)
			backing.strings = append(backing.strings, keyBacking, valueBacking)
			backing.headers[index].key = keyPtr
			backing.headers[index].value = valuePtr
			index++
		}

		backing.array = bidirectionalStreamHeaderArray{
			count:    uintptr(headerLen),
			capacity: uintptr(headerLen),
			headers:  uintptr(unsafe.Pointer(&backing.headers[0])),
		}
		result := cronet.BidirectionalStreamStart(c.ptr, url, int32(priority), method,
			uintptr(unsafe.Pointer(&backing.array)), endOfStream) == 0
		runtime.KeepAlive(backing)
		return result
	}

	return cronet.BidirectionalStreamStart(c.ptr, url, int32(priority), method, 0, endOfStream) == 0
}

func (s BidirectionalStream) DisableAutoFlush(disable bool) {
	cronet.BidirectionalStreamDisableAutoFlush(s.ptr, disable)
}

func (s BidirectionalStream) DelayRequestHeadersUntilFlush(delay bool) {
	cronet.BidirectionalStreamDelayRequestHeadersUntilFlush(s.ptr, delay)
}

func (s BidirectionalStream) Read(buffer []byte) int {
	if len(buffer) == 0 {
		return int(cronet.BidirectionalStreamRead(s.ptr, 0, 0))
	}
	return int(cronet.BidirectionalStreamRead(s.ptr, uintptr(unsafe.Pointer(&buffer[0])), int32(len(buffer))))
}

func (s BidirectionalStream) Write(buffer []byte, endOfStream bool) int {
	if len(buffer) == 0 {
		return int(cronet.BidirectionalStreamWrite(s.ptr, 0, 0, endOfStream))
	}
	return int(cronet.BidirectionalStreamWrite(s.ptr, uintptr(unsafe.Pointer(&buffer[0])), int32(len(buffer)), endOfStream))
}

func (s BidirectionalStream) Flush() {
	cronet.BidirectionalStreamFlush(s.ptr)
}

func (s BidirectionalStream) Cancel() {
	cronet.BidirectionalStreamCancel(s.ptr)
}
