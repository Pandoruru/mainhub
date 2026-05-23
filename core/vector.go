package core

import "math"

type Vector2D struct {
	X, Y float64
}

func GetDistance(v1, v2 Vector2D) float64 {
	return math.Sqrt(math.Pow(v1.X-v2.X, 2) + math.Pow(v1.Y-v2.Y, 2))
}
