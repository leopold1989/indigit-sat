import * as THREE from "three";
import { NIGHT_FILL, TERMINATOR_HI, TERMINATOR_LO } from "./earth-schematic.ts";

export const EARTH_TEXTURE_PATH = "earth/land-ocean-ice-2048.jpg";

// 影像是等经纬度，北在上。TextureLoader 的 flipY 把图像顶行放到 UV v=1，也就是球体 +Y。
// 这只是贴到轨道几何帧上的示意，不是地固经纬度，也没有历元。

const earthVertexShader = `
  varying vec2 vUv;
  varying vec3 vNormal;
  varying vec3 vView;
  void main() {
    vUv = uv;
    vec4 worldPosition = modelMatrix * vec4(position, 1.0);
    vNormal = normalize(mat3(modelMatrix) * normal);
    vView = cameraPosition - worldPosition.xyz;
    gl_Position = projectionMatrix * viewMatrix * worldPosition;
  }
`;

const earthFragmentShader = `
  uniform sampler2D map;
  uniform vec3 sunDirection;
  varying vec2 vUv;
  varying vec3 vNormal;
  varying vec3 vView;
  void main() {
    vec3 albedo = texture2D(map, vUv).rgb;
    vec3 normal = normalize(vNormal);
    vec3 sun = normalize(sunDirection);
    float facing = dot(normal, sun);
    float span = ${glsl(TERMINATOR_HI - TERMINATOR_LO)};
    float t = clamp((facing - ${glsl(TERMINATOR_LO)}) / span, 0.0, 1.0);
    float day = t * t * (3.0 - 2.0 * t);
    float water = smoothstep(0.05, 0.18, albedo.b - max(albedo.r, albedo.g));
    vec3 viewDirection = normalize(vView);
    vec3 halfDirection = normalize(sun + viewDirection);
    float spec = pow(max(dot(normal, halfDirection), 0.0), 64.0) * water * 0.12;
    vec3 color = albedo * mix(${glsl(NIGHT_FILL)}, 1.0, day) + vec3(spec);
    gl_FragColor = linearToOutputTexel(vec4(color, 1.0));
  }
`;

const atmosphereVertexShader = `
  varying vec3 vNormal;
  varying vec3 vView;
  void main() {
    vec4 worldPosition = modelMatrix * vec4(position, 1.0);
    vNormal = normalize(mat3(modelMatrix) * normal);
    vView = cameraPosition - worldPosition.xyz;
    gl_Position = projectionMatrix * viewMatrix * worldPosition;
  }
`;

const atmosphereFragmentShader = `
  uniform vec3 sunDirection;
  varying vec3 vNormal;
  varying vec3 vView;
  void main() {
    vec3 normal = normalize(vNormal);
    vec3 viewDirection = normalize(vView);
    float fresnel = pow(1.0 - clamp(dot(normal, viewDirection), 0.0, 1.0), 2.8);
    float facing = dot(normal, normalize(sunDirection));
    float span = ${glsl(TERMINATOR_HI - TERMINATOR_LO)};
    float t = clamp((facing - ${glsl(TERMINATOR_LO)}) / span, 0.0, 1.0);
    float day = t * t * (3.0 - 2.0 * t);
    float alpha = fresnel * mix(0.06, 0.34, day);
    vec3 tint = vec3(0.55, 0.68, 0.78);
    gl_FragColor = linearToOutputTexel(vec4(tint, alpha));
  }
`;

export function loadEarthTexture(
  url: string,
  anisotropy: number,
  onBytes?: (loaded: number, total: number) => void,
): Promise<THREE.Texture> {
  return new Promise((resolve, reject) => {
    const loader = new THREE.TextureLoader();
    loader.load(
      url,
      (texture) => {
        texture.colorSpace = THREE.SRGBColorSpace;
        texture.wrapS = THREE.RepeatWrapping;
        texture.wrapT = THREE.ClampToEdgeWrapping;
        texture.magFilter = THREE.LinearFilter;
        texture.minFilter = THREE.LinearMipmapLinearFilter;
        texture.generateMipmaps = true;
        texture.anisotropy = Math.max(1, anisotropy);
        texture.needsUpdate = true;
        resolve(texture);
      },
      (event) => {
        if (event.lengthComputable) onBytes?.(event.loaded, event.total);
      },
      () => reject(new Error("自然色地球影像没有载入")),
    );
  });
}

export function createEarthMaterial(map: THREE.Texture, sunDisplay: THREE.Vector3): THREE.ShaderMaterial {
  return new THREE.ShaderMaterial({
    uniforms: {
      map: { value: map },
      sunDirection: { value: sunDisplay.clone().normalize() },
    },
    vertexShader: earthVertexShader,
    fragmentShader: earthFragmentShader,
  });
}

/** 略大于地表的一层淡晕。昼侧边缘稍亮，夜侧几乎没有。不是辉光后处理。 */
export function createAtmosphereMaterial(sunDisplay: THREE.Vector3): THREE.ShaderMaterial {
  return new THREE.ShaderMaterial({
    uniforms: {
      sunDirection: { value: sunDisplay.clone().normalize() },
    },
    vertexShader: atmosphereVertexShader,
    fragmentShader: atmosphereFragmentShader,
    transparent: true,
    depthWrite: false,
    side: THREE.FrontSide,
  });
}

function glsl(value: number): string {
  const text = value.toFixed(4);
  return text.includes(".") ? text.replace(/0+$/, "").replace(/\.$/, ".0") : `${text}.0`;
}
