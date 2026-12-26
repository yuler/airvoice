.pragma library

// Minimal, zero-dependency ISO/IEC 18004 QR Code encoder (Byte mode, EC Level M, versions 1-40).
// Returns { size: N, modules: Uint8Array/Array(N*N) } where 1 = dark, 0 = light.

// Table entries per version (1..40) for EC Level M (ISO/IEC 18004 Table 9):
// [ecCodewordsPerBlock, group1Blocks, group1DataCW, group2Blocks, group2DataCW]
var EC_M_TABLE = [
  null,
  [10, 1, 16, 0, 0],     // v1
  [16, 1, 28, 0, 0],     // v2
  [26, 1, 44, 0, 0],     // v3
  [18, 2, 32, 0, 0],     // v4
  [24, 2, 43, 0, 0],     // v5
  [16, 4, 27, 0, 0],     // v6
  [18, 4, 31, 0, 0],     // v7
  [22, 2, 38, 2, 39],    // v8
  [22, 3, 36, 2, 37],    // v9
  [26, 4, 43, 1, 44],    // v10
  [30, 1, 50, 4, 51],    // v11
  [22, 6, 36, 2, 37],    // v12
  [22, 8, 37, 1, 38],    // v13
  [24, 4, 40, 5, 41],    // v14
  [24, 5, 41, 5, 42],    // v15
  [28, 7, 45, 3, 46],    // v16
  [28, 10, 46, 1, 47],   // v17
  [26, 9, 43, 4, 44],    // v18
  [26, 3, 44, 11, 45],   // v19
  [26, 3, 41, 13, 42],   // v20
  [26, 17, 42, 0, 0],    // v21
  [28, 17, 46, 0, 0],    // v22
  [28, 4, 47, 14, 48],   // v23
  [28, 6, 45, 14, 46],   // v24
  [28, 8, 47, 13, 48],   // v25
  [28, 19, 46, 4, 47],   // v26
  [28, 22, 45, 3, 46],   // v27
  [28, 3, 45, 23, 46],   // v28
  [28, 21, 45, 7, 46],   // v29
  [28, 19, 47, 10, 48],  // v30
  [28, 2, 46, 29, 47],   // v31
  [28, 10, 46, 23, 47],  // v32
  [28, 14, 46, 21, 47],  // v33
  [28, 14, 46, 23, 47],  // v34
  [28, 12, 47, 26, 48],  // v35
  [28, 6, 47, 34, 48],   // v36
  [28, 29, 46, 14, 47],  // v37
  [28, 13, 46, 32, 47],  // v38
  [28, 40, 47, 7, 48],   // v39
  [28, 18, 47, 31, 48]   // v40
]

var ALIGN_POS = [
  [],
  [],
  [6, 18],
  [6, 22],
  [6, 26],
  [6, 30],
  [6, 34],
  [6, 22, 38],
  [6, 24, 42],
  [6, 26, 46],
  [6, 28, 50],
  [6, 30, 54],
  [6, 32, 58],
  [6, 34, 62],
  [6, 26, 46, 66],
  [6, 26, 48, 70],
  [6, 26, 50, 74],
  [6, 30, 54, 78],
  [6, 30, 56, 82],
  [6, 30, 58, 86],
  [6, 34, 62, 90],
  [6, 28, 50, 72, 94],
  [6, 26, 50, 74, 98],
  [6, 30, 54, 78, 102],
  [6, 28, 54, 80, 106],
  [6, 32, 58, 84, 110],
  [6, 30, 58, 86, 114],
  [6, 34, 62, 90, 118],
  [6, 26, 50, 74, 98, 122],
  [6, 30, 54, 78, 102, 126],
  [6, 26, 52, 78, 104, 130],
  [6, 30, 56, 82, 108, 134],
  [6, 34, 60, 86, 112, 138],
  [6, 30, 58, 86, 114, 142],
  [6, 34, 62, 90, 118, 146],
  [6, 30, 54, 78, 102, 126, 150],
  [6, 24, 50, 76, 102, 128, 154],
  [6, 28, 54, 80, 106, 132, 158],
  [6, 32, 58, 84, 110, 136, 162],
  [6, 26, 54, 82, 110, 138, 166],
  [6, 30, 58, 86, 114, 142, 170]
]

// Format info bits for EC Level M (00) and masks 0..7 (15-bit BCH XOR 0x5412)
var FORMAT_BITS_M = [
  0x5412, 0x5125, 0x5E7C, 0x5B4B, 0x45F9, 0x40CE, 0x4F97, 0x4AA0
]

// Version info bits for versions 7..40 (18-bit BCH with generator 0x1F25)
var VERSION_BITS = {}
;(function initVersionBits() {
  for (var v = 7; v <= 40; v++) {
    var d = v << 12
    var rem = d
    for (var i = 17; i >= 12; i--) {
      if ((rem >> i) & 1) rem ^= 0x1F25 << (i - 12)
    }
    VERSION_BITS[v] = d | rem
  }
})()

var GF_EXP = []
var GF_LOG = []
;(function initGF() {
  var x = 1
  for (var i = 0; i < 255; i++) {
    GF_EXP[i] = x
    GF_LOG[x] = i
    x <<= 1
    if (x & 0x100) x ^= 0x11D
  }
  for (var j = 255; j < 512; j++) {
    GF_EXP[j] = GF_EXP[j - 255]
  }
})()

function gfMul(a, b) {
  if (a === 0 || b === 0) return 0
  return GF_EXP[GF_LOG[a] + GF_LOG[b]]
}

function rsGeneratorPoly(degree) {
  var poly = [1]
  for (var i = 0; i < degree; i++) {
    var next = []
    for (var j = 0; j < poly.length + 1; j++) next.push(0)
    var factor = GF_EXP[i]
    for (var k = 0; k < poly.length; k++) {
      next[k] ^= poly[k]
      next[k + 1] ^= gfMul(poly[k], factor)
    }
    poly = next
  }
  return poly
}

function rsRemainder(data, ecLen) {
  var gen = rsGeneratorPoly(ecLen)
  var rem = []
  for (var i = 0; i < ecLen; i++) rem.push(0)
  for (var d = 0; d < data.length; d++) {
    var factor = data[d] ^ rem.shift()
    rem.push(0)
    if (factor !== 0) {
      for (var j = 0; j < ecLen; j++) {
        rem[j] ^= gfMul(gen[j + 1], factor)
      }
    }
  }
  return rem
}

function utf8Bytes(str) {
  var out = []
  for (var i = 0; i < str.length; i++) {
    var c = str.charCodeAt(i)
    if (c < 0x80) {
      out.push(c)
    } else if (c < 0x800) {
      out.push(0xC0 | (c >> 6), 0x80 | (c & 0x3F))
    } else if (c >= 0xD800 && c <= 0xDBFF && i + 1 < str.length) {
      var c2 = str.charCodeAt(++i)
      var cp = 0x10000 + (((c & 0x3FF) << 10) | (c2 & 0x3FF))
      out.push(
        0xF0 | (cp >> 18),
        0x80 | ((cp >> 12) & 0x3F),
        0x80 | ((cp >> 6) & 0x3F),
        0x80 | (cp & 0x3F)
      )
    } else {
      out.push(0xE0 | (c >> 12), 0x80 | ((c >> 6) & 0x3F), 0x80 | (c & 0x3F))
    }
  }
  return out
}

function pickVersion(byteLen) {
  for (var v = 1; v < EC_M_TABLE.length; v++) {
    var t = EC_M_TABLE[v]
    var totalDataCW = t[1] * t[2] + t[3] * t[4]
    var countBits = v <= 9 ? 8 : 16
    var neededBits = 4 + countBits + byteLen * 8
    if (neededBits <= totalDataCW * 8) return v
  }
  return -1
}

function buildCodewords(bytes, version) {
  var t = EC_M_TABLE[version]
  var ecLen = t[0]
  var g1Blocks = t[1], g1Data = t[2]
  var g2Blocks = t[3], g2Data = t[4]
  var totalDataCW = g1Blocks * g1Data + g2Blocks * g2Data

  var bits = []
  function pushBits(val, len) {
    for (var i = len - 1; i >= 0; i--) {
      bits.push((val >> i) & 1)
    }
  }

  pushBits(0x4, 4) // Byte mode
  pushBits(bytes.length, version <= 9 ? 8 : 16)
  for (var i = 0; i < bytes.length; i++) pushBits(bytes[i], 8)

  // Terminator (up to 4 zero bits)
  var maxBits = totalDataCW * 8
  for (var k = 0; k < 4 && bits.length < maxBits; k++) bits.push(0)
  while (bits.length % 8 !== 0) bits.push(0)

  var dataCW = []
  for (var b = 0; b < bits.length; b += 8) {
    var byteVal = 0
    for (var j = 0; j < 8; j++) byteVal = (byteVal << 1) | bits[b + j]
    dataCW.push(byteVal)
  }
  var pad = [0xEC, 0x11]
  var pIdx = 0
  while (dataCW.length < totalDataCW) {
    dataCW.push(pad[pIdx])
    pIdx ^= 1
  }

  // Split into blocks and compute RS EC codewords
  var dataBlocks = []
  var ecBlocks = []
  var offset = 0
  for (var b1 = 0; b1 < g1Blocks; b1++) {
    var blk1 = dataCW.slice(offset, offset + g1Data)
    offset += g1Data
    dataBlocks.push(blk1)
    ecBlocks.push(rsRemainder(blk1, ecLen))
  }
  for (var b2 = 0; b2 < g2Blocks; b2++) {
    var blk2 = dataCW.slice(offset, offset + g2Data)
    offset += g2Data
    dataBlocks.push(blk2)
    ecBlocks.push(rsRemainder(blk2, ecLen))
  }

  // Interleave data codewords, then EC codewords
  var out = []
  var maxDataLen = Math.max(g1Data, g2Data)
  for (var c = 0; c < maxDataLen; c++) {
    for (var bi = 0; bi < dataBlocks.length; bi++) {
      if (c < dataBlocks[bi].length) out.push(dataBlocks[bi][c])
    }
  }
  for (var e = 0; e < ecLen; e++) {
    for (var ei = 0; ei < ecBlocks.length; ei++) {
      out.push(ecBlocks[ei][e])
    }
  }
  return out
}

function buildMatrix(version, codewords) {
  var size = version * 4 + 17
  var mods = []
  var isFunc = []
  for (var i = 0; i < size * size; i++) {
    mods.push(0)
    isFunc.push(false)
  }

  function setFunc(r, c, dark) {
    if (r < 0 || r >= size || c < 0 || c >= size) return
    mods[r * size + c] = dark ? 1 : 0
    isFunc[r * size + c] = true
  }

  // Finder patterns + separators
  function drawFinder(top, left) {
    for (var dr = -1; dr <= 7; dr++) {
      for (var dc = -1; dc <= 7; dc++) {
        var r = top + dr
        var c = left + dc
        if (r < 0 || r >= size || c < 0 || c >= size) continue
        var dist = Math.max(Math.abs(dr - 3), Math.abs(dc - 3))
        setFunc(r, c, dist !== 2 && dist !== 4)
      }
    }
  }
  drawFinder(0, 0)
  drawFinder(0, size - 7)
  drawFinder(size - 7, 0)

  // Timing patterns
  for (var t = 8; t < size - 8; t++) {
    setFunc(6, t, t % 2 === 0)
    setFunc(t, 6, t % 2 === 0)
  }

  // Alignment patterns
  var align = ALIGN_POS[version]
  for (var ai = 0; ai < align.length; ai++) {
    for (var aj = 0; aj < align.length; aj++) {
      if ((ai === 0 && aj === 0) ||
          (ai === 0 && aj === align.length - 1) ||
          (ai === align.length - 1 && aj === 0)) {
        continue
      }
      var cr = align[ai]
      var cc = align[aj]
      for (var dr2 = -2; dr2 <= 2; dr2++) {
        for (var dc2 = -2; dc2 <= 2; dc2++) {
          var d2 = Math.max(Math.abs(dr2), Math.abs(dc2))
          setFunc(cr + dr2, cc + dc2, d2 !== 1)
        }
      }
    }
  }

  // Dark module & reserve format info areas
  setFunc(size - 8, 8, true)
  for (var f = 0; f < 9; f++) {
    if (!isFunc[8 * size + f]) setFunc(8, f, false)
    if (!isFunc[f * size + 8]) setFunc(f, 8, false)
  }
  for (var f2 = 0; f2 < 8; f2++) {
    setFunc(8, size - 1 - f2, false)
    setFunc(size - 1 - f2, 8, false)
  }

  // Version info for versions >= 7
  if (version >= 7) {
    var vBits = VERSION_BITS[version]
    for (var vi = 0; vi < 18; vi++) {
      var bit = ((vBits >> vi) & 1) === 1
      var a = Math.floor(vi / 3)
      var b = size - 11 + (vi % 3)
      setFunc(a, b, bit)
      setFunc(b, a, bit)
    }
  }

  // Place data bits in zigzag columns
  var bitIdx = 0
  var totalBits = codewords.length * 8
  for (var right = size - 1; right >= 1; right -= 2) {
    if (right === 6) right = 5
    for (var vert = 0; vert < size; vert++) {
      for (var j = 0; j < 2; j++) {
        var col = right - j
        var upward = ((right + 1) & 2) === 0
        var row = upward ? size - 1 - vert : vert
        if (!isFunc[row * size + col]) {
          var dark = false
          if (bitIdx < totalBits) {
            dark = ((codewords[bitIdx >> 3] >> (7 - (bitIdx & 7))) & 1) === 1
            bitIdx++
          }
          mods[row * size + col] = dark ? 1 : 0
        }
      }
    }
  }

  return { size: size, mods: mods, isFunc: isFunc }
}

function maskBit(mask, r, c) {
  switch (mask) {
    case 0: return (r + c) % 2 === 0
    case 1: return r % 2 === 0
    case 2: return c % 3 === 0
    case 3: return (r + c) % 3 === 0
    case 4: return (Math.floor(r / 2) + Math.floor(c / 3)) % 2 === 0
    case 5: return ((r * c) % 2) + ((r * c) % 3) === 0
    case 6: return (((r * c) % 2) + ((r * c) % 3)) % 2 === 0
    case 7: return (((r + c) % 2) + ((r * c) % 3)) % 2 === 0
  }
  return false
}

function writeFormat(mods, size, mask) {
  var bits = FORMAT_BITS_M[mask]
  for (var i = 0; i < 6; i++) mods[i * size + 8] = (bits >> i) & 1
  mods[7 * size + 8] = (bits >> 6) & 1
  mods[8 * size + 8] = (bits >> 7) & 1
  mods[8 * size + 7] = (bits >> 8) & 1
  for (var j = 9; j < 15; j++) mods[8 * size + (14 - j)] = (bits >> j) & 1

  for (var k = 0; k < 8; k++) mods[8 * size + (size - 1 - k)] = (bits >> k) & 1
  for (var m = 8; m < 15; m++) mods[(size - 15 + m) * size + 8] = (bits >> m) & 1
}

function penaltyScore(mods, size) {
  var score = 0
  // Horizontal & vertical runs
  for (var r = 0; r < size; r++) {
    var hRun = 1, vRun = 1
    for (var c = 1; c < size; c++) {
      if (mods[r * size + c] === mods[r * size + c - 1]) hRun++
      else { if (hRun >= 5) score += 3 + (hRun - 5); hRun = 1 }
      if (mods[c * size + r] === mods[(c - 1) * size + r]) vRun++
      else { if (vRun >= 5) score += 3 + (vRun - 5); vRun = 1 }
    }
    if (hRun >= 5) score += 3 + (hRun - 5)
    if (vRun >= 5) score += 3 + (vRun - 5)
  }
  // 2x2 blocks
  for (var r2 = 0; r2 < size - 1; r2++) {
    for (var c2 = 0; c2 < size - 1; c2++) {
      var v = mods[r2 * size + c2]
      if (v === mods[r2 * size + c2 + 1] &&
          v === mods[(r2 + 1) * size + c2] &&
          v === mods[(r2 + 1) * size + c2 + 1]) {
        score += 3
      }
    }
  }
  return score
}

function encode(text) {
  var str = String(text || "")
  if (!str) return null
  var bytes = utf8Bytes(str)
  var version = pickVersion(bytes.length)
  if (version < 0) return null

  var codewords = buildCodewords(bytes, version)
  var base = buildMatrix(version, codewords)
  var size = base.size

  var bestMask = 0
  var bestScore = 1e9
  var bestMods = null

  for (var mask = 0; mask < 8; mask++) {
    var candidate = base.mods.slice()
    for (var r = 0; r < size; r++) {
      for (var c = 0; c < size; c++) {
        if (!base.isFunc[r * size + c] && maskBit(mask, r, c)) {
          candidate[r * size + c] ^= 1
        }
      }
    }
    writeFormat(candidate, size, mask)
    var sc = penaltyScore(candidate, size)
    if (sc < bestScore) {
      bestScore = sc
      bestMask = mask
      bestMods = candidate
    }
  }

  return { size: size, modules: bestMods }
}
