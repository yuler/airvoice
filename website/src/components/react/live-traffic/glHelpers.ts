export function compileShader(
  gl: WebGLRenderingContext,
  type: number,
  source: string,
): WebGLShader | null {
  const shader = gl.createShader(type);
  if (!shader) return null;
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    gl.deleteShader(shader);
    return null;
  }
  return shader;
}

export function createProgram(
  gl: WebGLRenderingContext,
  vertSrc: string,
  fragSrc: string,
): WebGLProgram | null {
  const vert = compileShader(gl, gl.VERTEX_SHADER, vertSrc);
  const frag = compileShader(gl, gl.FRAGMENT_SHADER, fragSrc);
  if (!vert || !frag) {
    if (vert) gl.deleteShader(vert);
    if (frag) gl.deleteShader(frag);
    return null;
  }
  const program = gl.createProgram();
  if (!program) return null;
  gl.attachShader(program, vert);
  gl.attachShader(program, frag);
  gl.linkProgram(program);
  gl.deleteShader(vert);
  gl.deleteShader(frag);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    gl.deleteProgram(program);
    return null;
  }
  return program;
}

/**
 * Generates an area-compensated, hexagonally staggered dot matrix over a horizontal
 * hyperbolic wormhole (s in [-1, 1], theta in [0, 2pi]).
 * Rings concentrate slightly toward the central throat (s = 0) so the pinched waist
 * reads with crisp architectural density while the wide mouths remain evenly spaced.
 */
export function buildWormholePoints(): { data: Float32Array; count: number } {
  const ringCount = 118;
  const minCircumferenceDots = 24;
  const maxCircumferenceDots = 92;
  const coords: number[] = [];

  for (let i = 0; i < ringCount; i++) {
    const t = (i / (ringCount - 1)) * 2 - 1; // -1 .. +1
    // Gentle concentration toward s = 0 while keeping wide mouths dense and silky
    const s = Math.sign(t) * Math.pow(Math.abs(t), 1.09);
    // Approximate normalized radius (0.16 at throat -> 1.0 at mouths)
    const radiusFactor = Math.sqrt(0.03 + s * s * 0.97);
    const thetaCount = Math.round(
      minCircumferenceDots + (maxCircumferenceDots - minCircumferenceDots) * radiusFactor,
    );
    const stagger = (i % 2) * (Math.PI / thetaCount);

    for (let j = 0; j < thetaCount; j++) {
      const theta = (j / thetaCount) * Math.PI * 2 + stagger;
      const seed = Math.abs(Math.sin(s * 91.317 + theta * 37.719) * 43758.5453) % 1;
      const weight = 0.88 + seed * 0.24;
      coords.push(s, theta, seed, weight);
    }
  }

  return { data: new Float32Array(coords), count: coords.length / 4 };
}
