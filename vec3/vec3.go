module vec3

import "math"

type Vec3 struct {
    e [3]int
}


func (v *Vec3) X() int {
    return v.e[0]
}

func (v *Vec3) Y() int {
    return v.e[1]
}

func (v *Vec3) Z() int {
    return v.e[2]
}

func (v *Vec3) Neg() Vec3 {
    return Vec3 {
        e: {-v.e[0], -v.e[1], -v.e[2]
    }
}

func (v *Vec3) Copy() Vec3 {
    return Vec3 {
        e: {v.e...}
    }
}

func (v *Vec3) Get(idx int) {
    if idx < 0 || idx > 2 {

    }
    return v.e[idx]
}

func (v *Vec3) AddVec(v2 *Vec3) Vec3 {
    for idx, val := range v.e {
        v.e[idx] += v2.e[idx]
    }

    // TODO: Should this return a copy?
    return v.Copy()
}

func (v *Vec3) Mult(t float64) Vec3 {
    for idx, val := range v.e {
        v.e[idx] *= t
    }

    // TODO: Should this return a copy?
    return v.Copy()
}


func (v *Vec3) Div(t float64) Vec3 {
    return v.Mult((1/t))
}

func (v *Vec3) LengthSquared() float64 {
    return v.e[0]*v.e[0] + v.e[1]*v.e[1] + v.e[2]*v.e[2]
}

func (v *Vec3) Length() float64 {
    return math.Sqrt(v.LengthSquared)
}
