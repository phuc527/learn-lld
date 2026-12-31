package food

import (
	"cmp"
	"slices"
)

// Strategy chọn một tài xế trong danh sách rảnh. free luôn có ít nhất 1 phần tử.
type Strategy func(free []*Rider, pickup Point) *Rider

const defaultStrategy = "nearest"

var strategies = map[string]Strategy{
	"nearest": nearest,
	"fairest": fairest,
}

// nearest ưu tiên giao nhanh: tài xế gần nhà hàng nhất.
func nearest(free []*Rider, pickup Point) *Rider {
	return slices.MinFunc(free, func(a, b *Rider) int {
		return cmp.Compare(a.Location.distance(pickup), b.Location.distance(pickup))
	})
}

// fairest ưu tiên chia đều thu nhập: tài xế đã giao ít đơn nhất.
func fairest(free []*Rider, _ Point) *Rider {
	return slices.MinFunc(free, func(a, b *Rider) int {
		return cmp.Compare(a.Delivered, b.Delivered)
	})
}
