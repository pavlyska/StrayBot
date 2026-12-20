package art

import (
	"image/png"
	"sync"
)

// Each concurrent encode borrows its own compression buffers.
type encoderPool struct{ pool sync.Pool }

func (p *encoderPool) Get() *png.EncoderBuffer {
	buf, _ := p.pool.Get().(*png.EncoderBuffer)
	return buf
}
func (p *encoderPool) Put(buf *png.EncoderBuffer) { p.pool.Put(buf) }

var fastPNG = png.Encoder{CompressionLevel: png.BestSpeed, BufferPool: &encoderPool{}}
