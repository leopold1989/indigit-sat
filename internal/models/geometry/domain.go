package geometry

// Applicability 说明几何参数参与发电和温度时用了哪些简化。
func Applicability() string {
	return "circular SSO approximation; no epoch; assumed nadir_body_axes; parametric body, solar arrays, and radiators; dimensions and normals are scheme inputs; each panel planform area is width_m times height_m; thickness does not enter that area; the mesh is not the geometry authority; attitude mode and array pointing do not rewrite these body-frame normals or the exported mesh"
}
