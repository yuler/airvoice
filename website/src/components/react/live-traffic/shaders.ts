// Custom GLSL ES 1.00 shaders for Airvoice's full-width 3D hyperbolic wormhole bridge:
// Left mouth: organic acoustic voice waves -> Center: pinched zero-knowledge throat
// -> Right mouth: structured, ordered text/token grid. Premultiplied alpha output.

export const WORMHOLE_VERT = /* glsl */ `
precision highp float;

// aParam: x = longitudinal s (-1..+1), y = ring angle theta (0..2pi),
//         z = per-dot jitter seed (0..1), w = dot weight (0.85..1.15)
attribute vec4 aParam;

uniform float uTime;
uniform float uDpr;
uniform float uAspect;
uniform float uHalfSpan;   // world X half-width so wormhole spans 100% viewport width
uniform float uMouthR;     // world radius at outer mouths
uniform float uActivity;   // 1.0 live, 0.22 offline
uniform vec2 uRotation;    // x = yaw parallax, y = pitch parallax
uniform vec4 uPulses[4];   // x = progress (-0.15..1.35), y = dir (+1 host, -1 client), z = strength, w = seed

varying float vShade;
varying float vThroat;
varying float vHostGlow;
varying float vClientGlow;
varying float vAlpha;

const float R_THROAT = 0.21;

mat3 rotX(float a) {
  float s = sin(a), c = cos(a);
  return mat3(1.0, 0.0, 0.0, 0.0, c, -s, 0.0, s, c);
}

mat3 rotY(float a) {
  float s = sin(a), c = cos(a);
  return mat3(c, 0.0, s, 0.0, 1.0, 0.0, -s, 0.0, c);
}

void main() {
  float s = aParam.x;       // -1 (left voice mouth) -> 0 (relay throat) -> +1 (right text mouth)
  float th = aParam.y;
  float seed = aParam.z;
  float weight = aParam.w;

  float absS = abs(s);
  float throatMask = exp(-s * s * 36.0); // tight peak right at the zero-knowledge event horizon

  // True Einstein-Rosen hyperbolic profile: pinched at s = 0, flaring smoothly to uMouthR at |s| = 1
  float flare = sqrt(max(0.01, uMouthR * uMouthR - R_THROAT * R_THROAT));
  float baseR = sqrt(R_THROAT * R_THROAT + (s * flare) * (s * flare));

  // Asymmetric Voice (left) vs Structured Text (right) surface modulation:
  // Left side breathes with organic multi-harmonic acoustic waves; right side settles into calm precision.
  float voiceZone = smoothstep(0.06, -0.58, s);
  float textZone = smoothstep(-0.04, 0.55, s);

  float voiceWave =
    (sin(s * 16.0 - uTime * 2.15 + cos(th * 2.0) * 0.7) * 0.046 +
     sin(s * 28.0 - uTime * 3.1 + th * 3.0) * 0.022) * voiceZone;

  float textRipple =
    sin(s * 22.0 - uTime * 1.15) * 0.008 * textZone;

  float r = baseR + (voiceWave + textRipple) * (0.35 + 0.65 * uActivity);

  // Evaluate up to 4 active directional pulses sweeping along s from -1..+1 (or +1..-1)
  float hostGlow = 0.0;
  float clientGlow = 0.0;

  for (int i = 0; i < 4; i++) {
    vec4 p = uPulses[i];
    float prog = p.x;
    float dir = p.y;
    float strength = p.z;
    float pSeed = p.w;

    if (strength > 0.001 && prog > -0.15 && prog < 1.35) {
      // Packet front position in s-space (-1.15 .. +1.15)
      float frontS = (prog * 2.3 - 1.15) * dir;
      float distS = s - frontS;
      float width = mix(0.22, 0.11, throatMask);
      float band = exp(-(distS * distS) / (width * width));
      float env = smoothstep(-0.1, 0.12, prog) * (1.0 - smoothstep(0.88, 1.25, prog));

      // Throat flashes brightly as the packet crosses s = 0 (prog ~ 0.5)
      float crossFlash = exp(-pow((prog - 0.5) * 5.2, 2.0)) * throatMask * 1.15;

      float energy = (band * 0.92 + crossFlash) * env * strength;

      if (dir > 0.0) {
        // Left side: organic acoustic swell; keep the pinched throat razor-taut while glowing brightly
        float waveBoost = mix(
          sin(distS * 24.0 + th * 2.0 + pSeed) * 0.052,
          0.020,
          textZone
        );
        r += energy * (0.036 + waveBoost) * (1.0 - throatMask * 0.72);
        hostGlow += energy;
      } else {
        r += energy * 0.022 * (1.0 - throatMask * 0.72);
        clientGlow += energy;
      }
    }
  }

  float ct = cos(th);
  float st = sin(th);

  // Subtle spiral twist around the wormhole throat (stronger near s = 0)
  float twist = s * 0.42 + throatMask * 0.12 * sin(uTime * 0.7);
  float ctw = cos(twist);
  float stw = sin(twist);
  float ry = r * (ct * ctw - st * stw);
  float rz = r * (ct * stw + st * ctw);

  vec3 pos = vec3(s * uHalfSpan, ry, rz);

  // Analytical surface normal of the hyperboloid
  float drds = (s * flare * flare) / max(0.08, baseR * uHalfSpan);
  vec3 normal = normalize(vec3(-drds, ry / max(0.05, r), rz / max(0.05, r)));

  // Apply gentle hover parallax rotation
  mat3 viewRot = rotX(uRotation.y) * rotY(uRotation.x);
  vec3 vPos = viewRot * pos;
  vec3 vNorm = normalize(viewRot * normal);

  float camZ = 4.25;
  float z = camZ - vPos.z;
  float persp = 2.08 / max(0.5, z);

  vec2 ndc = vec2((vPos.x * persp) / max(0.4, uAspect), vPos.y * persp);
  gl_Position = vec4(ndc, clamp(-vPos.z * 0.25, -0.95, 0.95), 1.0);

  // cobe-style architectural lighting + rim emphasis + horizontal edge feathering
  vec3 viewDir = normalize(vec3(0.0, 0.0, camZ) - vPos);
  vec3 keyLight = normalize(vec3(-0.22, 0.65, 0.72));
  float ndl = max(dot(vNorm, keyLight), 0.0);
  float facing = dot(vNorm, viewDir);
  float rim = pow(1.0 - clamp(abs(facing), 0.0, 1.0), 1.85);

  float frontMask = smoothstep(-0.32, 0.58, facing);
  float depthFade = smoothstep(-1.45, 1.15, vPos.z);

  // Softly fade only the outermost 6% of left & right edges so the wormhole spans full width
  float edgeFade = 1.0 - smoothstep(0.94, 1.0, absS);

  vShade = clamp(0.24 + 0.52 * ndl + 0.34 * rim + throatMask * 0.22, 0.0, 1.0);
  vThroat = throatMask;
  vHostGlow = clamp(hostGlow, 0.0, 1.35);
  vClientGlow = clamp(clientGlow, 0.0, 1.35);

  float totalGlow = max(vHostGlow, vClientGlow);
  float baseAlpha = mix(0.14, 0.88, frontMask * (0.45 + 0.55 * depthFade));
  baseAlpha = mix(baseAlpha, 0.96, throatMask * 0.55);
  vAlpha = clamp((baseAlpha * (0.68 + 0.32 * uActivity) + totalGlow * 0.72) * edgeFade, 0.0, 1.0);

  // Higher density and crispness near the throat; delicate halftone dots across the wings
  float sizePx = (1.55 + 0.95 * frontMask + 0.45 * depthFade + throatMask * 0.65 + totalGlow * 1.55) * weight;
  gl_PointSize = clamp(sizePx * persp * uDpr * 1.95, 1.35 * uDpr, 10.5 * uDpr);
}
`;

export const WORMHOLE_FRAG = /* glsl */ `
precision highp float;

uniform float uDark;
uniform float uActivity;

varying float vShade;
varying float vThroat;
varying float vHostGlow;
varying float vClientGlow;
varying float vAlpha;

void main() {
  if (vAlpha <= 0.004) discard;

  vec2 c = gl_PointCoord - 0.5;
  float d = length(c);
  if (d > 0.5) discard;

  float disc = 1.0 - smoothstep(0.28, 0.50, d);

  // Strictly monochrome base surface following DESIGN.md
  vec3 darkLo = vec3(0.25, 0.27, 0.33);
  vec3 darkHi = vec3(0.90, 0.91, 0.94);
  vec3 lightLo = vec3(0.58, 0.60, 0.66);
  vec3 lightHi = vec3(0.09, 0.09, 0.11);

  vec3 baseCol = mix(
    mix(lightLo, lightHi, vShade),
    mix(darkLo, darkHi, vShade),
    uDark
  );

  // Subtle accent blue tint right on the central event horizon ring when live
  vec3 accent = vec3(0.0, 0.431, 0.996); // #006efe
  vec3 throatTint = mix(accent, vec3(0.22, 0.58, 1.0), uDark);
  baseCol = mix(baseCol, throatTint, vThroat * 0.36 * smoothstep(0.25, 0.85, uActivity));

  // Directional pulse highlights
  vec3 hostCol = mix(accent, vec3(0.14, 0.56, 1.0), uDark);
  vec3 clientCol = mix(vec3(0.22, 0.54, 0.96), vec3(0.72, 0.88, 1.0), uDark);

  vec3 col = baseCol;
  col = mix(col, hostCol, clamp(vHostGlow * 0.95, 0.0, 1.0));
  col = mix(col, clientCol, clamp(vClientGlow * 0.92, 0.0, 1.0));

  // Offline neutral desaturation
  float luma = dot(col, vec3(0.299, 0.587, 0.114));
  col = mix(vec3(luma), col, smoothstep(0.15, 0.65, uActivity));

  float a = disc * vAlpha;
  gl_FragColor = vec4(col * a, a);
}
`;

// Pass 2: Voice-to-text stream particles, ack return particles, event-horizon nodes & room anchors
export const STREAM_VERT = /* glsl */ `
precision highp float;

// aPos: world XYZ
// aMeta: x = kind (0 = host voice/text pulse, 1 = client ack pulse, 2 = room anchor, 3 = ambient core guide),
//        y = alpha (0..1), z = sizePx, w = emphasis (0..1)
attribute vec3 aPos;
attribute vec4 aMeta;

uniform float uDpr;
uniform float uAspect;
uniform vec2 uRotation;

varying float vKind;
varying float vAlpha;
varying float vEmphasis;

mat3 rotX(float a) {
  float s = sin(a), c = cos(a);
  return mat3(1.0, 0.0, 0.0, 0.0, c, -s, 0.0, s, c);
}

mat3 rotY(float a) {
  float s = sin(a), c = cos(a);
  return mat3(c, 0.0, s, 0.0, 1.0, 0.0, -s, 0.0, c);
}

void main() {
  mat3 viewRot = rotX(uRotation.y) * rotY(uRotation.x);
  vec3 vPos = viewRot * aPos;

  float camZ = 4.25;
  float z = camZ - vPos.z;
  float persp = 2.08 / max(0.5, z);

  vec2 ndc = vec2((vPos.x * persp) / max(0.4, uAspect), vPos.y * persp);
  gl_Position = vec4(ndc, clamp(-vPos.z * 0.25, -0.95, 0.95), 1.0);

  vKind = aMeta.x;
  vAlpha = aMeta.y;
  vEmphasis = aMeta.w;

  gl_PointSize = clamp(aMeta.z * persp * uDpr * 1.95, 1.2 * uDpr, 16.0 * uDpr);
}
`;

export const STREAM_FRAG = /* glsl */ `
precision highp float;

uniform float uDark;

varying float vKind;
varying float vAlpha;
varying float vEmphasis;

void main() {
  if (vAlpha <= 0.003) discard;

  vec2 c = gl_PointCoord - 0.5;
  float d = length(c);
  if (d > 0.5) discard;

  float core = 1.0 - smoothstep(0.18, 0.36, d);
  float halo = (1.0 - smoothstep(0.16, 0.50, d)) * 0.46 * vEmphasis;
  float shape = clamp(core + halo, 0.0, 1.0);

  vec3 hostCol = vec3(0.0, 0.431, 0.996); // #006efe
  vec3 clientCol = mix(vec3(0.24, 0.54, 0.95), vec3(0.76, 0.90, 1.0), uDark);
  vec3 anchorCol = mix(hostCol, vec3(0.32, 0.68, 1.0), uDark);
  vec3 guideCol = mix(vec3(0.42, 0.45, 0.52), vec3(0.55, 0.60, 0.70), uDark);

  vec3 col = hostCol;
  if (vKind > 2.5) {
    col = guideCol;
  } else if (vKind > 1.5) {
    col = anchorCol;
  } else if (vKind > 0.5) {
    col = clientCol;
  }

  // Hot white-blue pinprick at the center of bright stream heads on dark mode
  if (vKind < 1.5 && uDark > 0.5) {
    col = mix(col, vec3(0.92, 0.97, 1.0), core * vEmphasis * 0.45);
  }

  float a = shape * vAlpha;
  gl_FragColor = vec4(col * a, a);
}
`;
