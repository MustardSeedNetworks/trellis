package survey

import (
	"image"
	"image/color"
)

const (
	// hatchLines is about how many hatching lines cross the longer side of a
	// plan, so that they are as far apart on a large image as on a small one.
	hatchLines = 60
	// minHatchPeriod keeps the lines of a small plan apart, in pixels.
	minHatchPeriod = 8
	// hatchLineShare is the part of the distance between two lines that one of
	// them takes up.
	hatchLineShare = 8
)

// The places in CombinedFloor.Adapters that have a hatching of their own.
const (
	secondAdapter = 1
	thirdAdapter  = 2
)

// hatchOtherAdapters marks the cells that do not come from the main adapter,
// which is owner 0. Each line is dark with a light edge, so it shows on every
// colour of the map and on a print without colour. The second adapter's lines
// rise to the right, the third one's fall, and any further one has both.
func hatchOtherAdapters(img *image.RGBA, owner [][]int, cellSize int) {
	size := img.Bounds().Size()
	period := max(minHatchPeriod, max(size.X, size.Y)/hatchLines)
	line := max(1, period/hatchLineShare)
	dark, light := color.RGBA{A: 255}, color.RGBA{R: 255, G: 255, B: 255, A: 255}

	for y := range size.Y {
		for x := range size.X {
			own := owner[y/cellSize][x/cellSize]
			if own == 0 {
				continue
			}
			rising, falling := (x+y)%period, (x-y+size.Y*period)%period
			var at int
			switch own {
			case secondAdapter:
				at = rising
			case thirdAdapter:
				at = falling
			default:
				at = min(rising, falling)
			}
			switch {
			case at < line:
				img.SetRGBA(x, y, dark)
			case at < 2*line:
				img.SetRGBA(x, y, light)
			}
		}
	}
}
