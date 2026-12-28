package vkgpu

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestVulkanSamplesChannelBlocks(t *testing.T) {
	for _, c := range testhost.GPUChannelBlocks() {
		t.Run(c.Format.String(), func(t *testing.T) {
			// Level 0 holds the case's row of blocks twice, and the levels below its first block.
			first := c.Data[:len(c.Data)/2]
			got := readCompressedTexels(t, c.Format, [3]compressedLevel{{slices.Concat(c.Data, c.Data), c.BytesPerRow}, {first, 0}, {first, 0}}, true)
			for i, texel := range got {
				x, y := i%8, i/8%4
				switch {
				case i >= 80:
					x, y = (i-80)%2, (i-80)/2
				case i >= 64:
					x, y = (i-64)%4, (i-64)/4
				}
				for ch, want := range c.Texels[y*8+x] {
					if d := math.Abs(float64(texel[ch] - want)); !(d <= float64(c.Tolerance)) {
						t.Errorf("texel %d channel %d = %g, want %g", i, ch, texel[ch], want)
					}
				}
			}
		})
	}
}
