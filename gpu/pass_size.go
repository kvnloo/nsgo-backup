package gpu

import (
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// maxPassSizes bounds how many passes a device remembers. An app that keeps making new targets starts over once it is reached.
const maxPassSizes = 256

// passKey tells a render pass from the others of a frame: its place in the encoder and what it draws to.
type passKey struct {
	index, layer, mip uint32
	color, depth      driver.GPUID
}

func passKeyOf(e *Encoder, colors []driver.GPUColorAttachment, depth *driver.GPUDepthStencilAttachment) passKey {
	var k passKey
	if e != nil {
		k.index = uint32(len(e.passes))
	}
	if len(colors) > 0 {
		k.color, k.layer, k.mip = colors[0].Texture, colors[0].ArrayLayer, colors[0].MipLevel
	}
	if depth != nil {
		k.depth = depth.Texture
	}
	return k
}

type passSizeEntry struct {
	key passKey
	n   int
}

// passSizes remembers how many commands each render pass recorded last. A frame mostly records what the frame before did, and a command list that grows by appending leaves several times its size behind as garbage, every frame. The lists cannot be used again themselves, as the backend reads them after the frame. The zero value is ready to use.
type passSizes struct {
	mu     sync.Mutex
	inline [4]passSizeEntry
	nInl   int
	last   map[passKey]int
}

// commands returns an empty command list with room for what the pass recorded last and a few more, and nil for a pass that is new or was empty.
func (s *passSizes) commands(k passKey) []driver.GPUCommand {
	s.mu.Lock()
	var n int
	if s.last == nil {
		for i := range s.nInl {
			if s.inline[i].key == k {
				n = s.inline[i].n
				break
			}
		}
	} else {
		n = s.last[k]
	}
	s.mu.Unlock()
	if n == 0 {
		return nil
	}
	return make([]driver.GPUCommand, 0, n+n/8)
}

func (s *passSizes) note(k passKey, n int) {
	s.mu.Lock()
	if s.last == nil {
		for i := range s.nInl {
			if s.inline[i].key == k {
				s.inline[i].n = n
				s.mu.Unlock()
				return
			}
		}
		if s.nInl < len(s.inline) {
			s.inline[s.nInl] = passSizeEntry{key: k, n: n}
			s.nInl++
			s.mu.Unlock()
			return
		}
		s.last = make(map[passKey]int, len(s.inline)+4)
		for i := range s.nInl {
			s.last[s.inline[i].key] = s.inline[i].n
		}
		s.nInl = 0
	} else if _, known := s.last[k]; !known && len(s.last) >= maxPassSizes {
		s.last = make(map[passKey]int, 8)
	}
	s.last[k] = n
	s.mu.Unlock()
}
