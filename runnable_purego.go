//go:build with_purego

package cronet

import (
	"unsafe"

	"github.com/sagernet/cronet-go/internal/cronet"
)

func (r Runnable) SetClientContext(context unsafe.Pointer) {
	cronet.RunnableSetClientContext(r.ptr, context)
}

func (r Runnable) ClientContext() unsafe.Pointer {
	return cronet.RunnableGetClientContext(r.ptr)
}

func (r Runnable) Run() {
	cronet.RunnableRun(r.ptr)
}
