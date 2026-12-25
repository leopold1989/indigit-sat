import * as THREE from "three";

/** 释放网格、线和点上的几何、材质与贴图。只给懒加载的 3D 视口用。 */
export function disposeObject3D(root: THREE.Object3D): void {
  root.traverse((obj) => {
    if (
      !(obj instanceof THREE.Mesh) &&
      !(obj instanceof THREE.Line) &&
      !(obj instanceof THREE.LineSegments) &&
      !(obj instanceof THREE.Points)
    ) {
      return;
    }
    obj.geometry.dispose();
    const materials = Array.isArray(obj.material) ? obj.material : [obj.material];
    for (const material of materials) {
      if (material instanceof THREE.Material) disposeMaterial(material);
    }
  });
}

export function disposeMaterial(material: THREE.Material): void {
  if (material instanceof THREE.ShaderMaterial) {
    for (const uniform of Object.values(material.uniforms)) {
      const value = uniform.value as unknown;
      if (value instanceof THREE.Texture) value.dispose();
    }
  }
  const mapped = material as THREE.Material & {
    map?: THREE.Texture | null;
    lightMap?: THREE.Texture | null;
    aoMap?: THREE.Texture | null;
    emissiveMap?: THREE.Texture | null;
    bumpMap?: THREE.Texture | null;
    normalMap?: THREE.Texture | null;
    displacementMap?: THREE.Texture | null;
    roughnessMap?: THREE.Texture | null;
    metalnessMap?: THREE.Texture | null;
    alphaMap?: THREE.Texture | null;
    envMap?: THREE.Texture | null;
  };
  mapped.map?.dispose();
  mapped.lightMap?.dispose();
  mapped.aoMap?.dispose();
  mapped.emissiveMap?.dispose();
  mapped.bumpMap?.dispose();
  mapped.normalMap?.dispose();
  mapped.displacementMap?.dispose();
  mapped.roughnessMap?.dispose();
  mapped.metalnessMap?.dispose();
  mapped.alphaMap?.dispose();
  mapped.envMap?.dispose();
  material.dispose();
}
