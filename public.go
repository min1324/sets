package sets

func UnionMux(dst, src *MuxSet) *MuxSet {
	return dst.Clone().Union(src)
}

func IntersectionMux(dst, src *MuxSet) *MuxSet {
	return dst.Clone().Intersection(src)
}

func DifferenceMux(dst, src *MuxSet) *MuxSet {
	return dst.Clone().Difference(src)
}

func ComplementMux(dst, src *MuxSet) *MuxSet {
	return dst.Clone().Complement(src)
}
