// ClickPlanet's territory shader (apps/frontend), trimmed to what a match draws: each pixel finds its lattice point's
// cell and wears its terrain, and a tile a nation holds wears that nation's flag, painted over its land from its capital.
uniform sampler2D atlasTexture;
uniform vec2 atlasTextureSize;

// Must match latticeCells.ts, which finds a direction's cell the same way.
#define FACES 20
uniform vec4 faceNormals[FACES];
uniform sampler2D latticeFaces;
uniform int latticeCols;
// The board's warp of the barycentric weights (lattice.ts): a, b and c, and w 1 when the board has one.
uniform vec4 latticeWarp;
uniform highp usampler2D tileCells;
// Each tile's owner, by texel: 0 neutral, else the nation's index plus one.
uniform highp usampler2D tileOwners;
uniform highp usampler2D terrain;
// Must match KINDS in domain/terrain.ts.
uniform vec3 terrainColours[12];

// Must match MOST_NATIONS in territoryLayer.ts.
#define MOST_NATIONS 16
// Each nation's flag in the atlas: x, y, width, height in texels from the top left; zero for none.
uniform vec4 nationFlags[MOST_NATIONS];
// Each nation's capital, xyz on the sphere, and w the half height of the flag painted over its land.
uniform vec4 nationFrames[MOST_NATIONS];
// Each nation's capital's texel, -1 for none.
uniform int nationCapitals[MOST_NATIONS];
// Each nation's capital's shields, and ClickPlanet's marks: the plain shield, each count up to the most, the crown.
uniform float nationShields[MOST_NATIONS];
uniform sampler2D shieldMarks;
uniform vec2 shieldCells;
uniform float shieldMost;
// The mean arc between two touching tiles, and the screen's pixel ratio: how large a tile is drawn.
uniform float tileSpacing;
uniform float pixelRatio;
// Your nation's capital, xyz on the sphere, and w the radius of the gold ring around it; w 0 for none.
uniform vec4 yourCapital;

// Must match CELL_COLUMNS and TILE_COLUMNS in territoryLayer.ts and TERRAIN_COLUMNS in terrain.ts.
const int CELL_COLUMNS = 256;
const int TILE_COLUMNS = 1024;
const int TERRAIN_COLUMNS = 2048;

// Must match domain/terrain.ts: the land's kinds, then the sea's, the last the open sea.
const uint LAND_KINDS = 8u;
const uint OPEN_SEA = 11u;

const float SHADE_JITTER = 0.04;
const float CELL_EDGE = 0.14;
const float EDGE_FROM = 10.0;
const float EDGE_FULL = 18.0;
// A held tile's edge, darker than a neutral one's, so the land of one nation reads as tiles.
const float HELD_EDGE = 0.22;
const float CAPITAL_DOT = 0.2;
const vec3 GOLD = vec3(1.0, 0.79, 0.24);
// The ring's width, of its radius.
const float RING_WIDTH = 0.16;

#include ../flagFrame.glsl;

varying vec3 vWorld;

uint popcount(uint bits) {
    bits = bits - ((bits >> 1u) & 0x55555555u);
    bits = (bits & 0x33333333u) + ((bits >> 2u) & 0x33333333u);
    return (((bits + (bits >> 4u)) & 0x0F0F0F0Fu) * 0x01010101u) >> 24u;
}

ivec2 nearestOnGrid(vec2 at) {
    vec2 corner = floor(at);
    vec2 r = at - corner;
    if (r.x + r.y < 1.0) {
        float rest = 1.0 - r.x - r.y;
        if (rest >= r.x && rest >= r.y) return ivec2(corner);
        return ivec2(corner) + (r.x >= r.y ? ivec2(1, 0) : ivec2(0, 1));
    }
    float far = r.x + r.y - 1.0;
    float right = 1.0 - r.y;
    float up = 1.0 - r.x;
    if (far >= right && far >= up) return ivec2(corner) + 1;
    return ivec2(corner) + (right >= up ? ivec2(1, 0) : ivec2(0, 1));
}

// The weights (wb, wc) whose warp is `target`: two Newton steps from the target itself, as lattice.ts's unwarp.
vec2 unwarped(vec2 target) {
    float a = latticeWarp.x;
    float b = latticeWarp.y;
    float c = latticeWarp.z;
    vec2 uv = target;
    for (int step = 0; step < 2; step++) {
        float wa = 1.0 - uv.x - uv.y;
        vec3 w = vec3(wa, uv);
        vec3 h = w * (1.0 + a * w + b * w * w) + c * wa * uv.x * uv.y;
        float sum = h.x + h.y + h.z;
        vec3 slope = 1.0 + 2.0 * a * w + 3.0 * b * w * w;
        float su = c * uv.y * (wa - uv.x);
        float sv = c * uv.x * (wa - uv.y);
        vec2 sumSlope = vec2(-slope.x + slope.y + 3.0 * su, -slope.x + slope.z + 3.0 * sv);
        vec2 rowB = (vec2(slope.y + su, sv) * sum - h.y * sumSlope) / (sum * sum);
        vec2 rowC = (vec2(su, slope.z + sv) * sum - h.z * sumSlope) / (sum * sum);
        vec2 f = h.yz / sum - target;
        float det = rowB.x * rowC.y - rowB.y * rowC.x;
        uv -= vec2(rowC.y * f.x - rowB.y * f.y, rowB.x * f.y - rowC.x * f.x) / det;
    }
    return uv;
}

vec4 faceTexel(int column, int face) {
    return texelFetch(latticeFaces, ivec2(column, face), 0);
}

int canonicalId(int face, int i, int j) {
    ivec4 corners = ivec4(faceTexel(5, face));
    vec4 at = faceTexel(6, face);
    vec4 by = faceTexel(7, face);
    int cols = latticeCols;
    if (i == 0 && j == 0) return corners.x;
    if (i == 0 && j == cols) return corners.y;
    if (i == cols) return corners.z;
    if (i == 0) return int(at.x) + j * int(by.x);
    if (j == 0) return int(at.y) + i * int(by.y);
    if (j == cols - i) return int(at.z) + i * int(by.z);
    return corners.w + (i - 1) * (cols - 2) - (i - 1) * (i - 2) / 2 + j - 1;
}

float shadeOf(int id) {
    uint h = uint(id) * 747796405u + 2891336453u;
    h = ((h >> ((h >> 28u) + 4u)) ^ h) * 277803737u;
    return float((h >> 22u) ^ h) / 4294967295.0;
}

// The distance from a cell's lattice point to its hexagonal edge, 0.5 at the edge; `offset` in lattice steps.
float hexReach(vec2 offset) {
    vec2 p = vec2(offset.x + 0.5 * offset.y, 0.8660254 * offset.y);
    return max(abs(p.x), max(abs(dot(p, vec2(0.5, 0.8660254))), abs(dot(p, vec2(0.5, -0.8660254)))));
}

float cellEdge(vec2 offset, float stepArc, float pixelArc) {
    float d = hexReach(offset);
    float pixel = pixelArc / stepArc;
    return (1.0 - smoothstep(0.4 * pixel, 1.6 * pixel, 0.5 - d)) * smoothstep(EDGE_FROM, EDGE_FULL, 1.0 / pixel);
}

vec2 flagUVof(vec3 ground, vec3 centre, vec3 east, vec3 north, vec2 halfSize) {
    vec2 offset = vec2(dot(ground, east), dot(ground, north));
    float reach = length(offset);
    float angle = atan(reach, dot(ground, centre));
    vec2 surface = reach > 1e-6 ? offset / reach * angle : vec2(0.0);
    return surface / halfSize * 0.5 + 0.5;
}

vec3 flagColourOf(vec4 frame, vec2 uv, vec2 across, vec2 upward) {
    vec2 within = step(vec2(0.0), uv) * step(uv, vec2(1.0));
    vec2 dx = across * within * frame.zw;
    vec2 dy = upward * within * frame.zw;
    vec2 texels = frame.zw * atlasTextureSize;
    float reach = 0.5 + 1.5 * max(length(dx * atlasTextureSize), length(dy * atlasTextureSize));
    vec2 inset = min(vec2(0.5), reach / texels);
    return onWhite(textureGrad(atlasTexture, frame.xy + clamp(uv, inset, 1.0 - inset) * frame.zw, dx, dy));
}

vec3 nationFlag(int nation, vec3 ground, vec3 acrossStep, vec3 upStep, vec3 land) {
    vec4 region = nationFlags[nation];
    if (region.z <= 0.0) return land;
    vec4 frame = nationFrames[nation];
    vec3 centre = frame.xyz;
    vec2 halfSize = vec2(frame.w * region.z / region.w, frame.w);
    vec3 east = normalize(vec3(centre.z, 0.0, -centre.x));
    if (abs(centre.y) > 0.9999) east = vec3(1.0, 0.0, 0.0);
    vec3 north = cross(centre, east);

    vec2 uv = flagUVof(ground, centre, east, north, halfSize);
    vec2 across = flagUVof(normalize(ground + acrossStep), centre, east, north, halfSize) - uv;
    vec2 upward = flagUVof(normalize(ground + upStep), centre, east, north, halfSize) - uv;
    return flagColourOf(atlasFrameOf(region), uv, across, upward);
}

// ClickPlanet's shield marks (display/fragment.glsl): the plain shield on a small tile, the count from 22 px.
vec4 shieldMark(float cell, vec2 coordinates) {
    vec2 at = vec2(mod(cell, shieldCells.x), floor(cell / shieldCells.x)) + coordinates + 0.5;
    return textureLod(shieldMarks, vec2(at.x / shieldCells.x, 1.0 - at.y / shieldCells.y), 0.0);
}

vec3 shielded(vec3 colour, float shields, vec3 ground, vec3 centre, float pixelArc) {
    vec3 east = normalize(vec3(centre.z, 0.0, -centre.x));
    if (abs(centre.y) > 0.9999) east = vec3(1.0, 0.0, 0.0);
    vec3 north = cross(centre, east);
    vec3 away = ground - centre;
    vec2 coordinates = vec2(dot(away, east), -dot(away, north)) / tileSpacing;
    float countShown = smoothstep(16.0, 22.0, tileSpacing / pixelArc / pixelRatio);
    float count = clamp(floor(shields + 0.5), 1.0, shieldMost);
    vec4 mark = mix(shieldMark(0.0, coordinates), shieldMark(count, coordinates), countShown);
    float inside = step(max(abs(coordinates.x), abs(coordinates.y)), 0.5);
    return mix(colour, mark.rgb, mark.a * inside);
}

// The gold ring, outlined in ink, around your capital.
vec3 withYourRing(vec3 colour, vec3 ground, float pixelArc) {
    if (yourCapital.w <= 0.0) return colour;
    float off = abs(distance(ground, yourCapital.xyz) - yourCapital.w);
    float halfWidth = max(yourCapital.w * RING_WIDTH, 2.0 * pixelArc) * 0.5;
    float ink = 1.0 - smoothstep(halfWidth + pixelArc, halfWidth + 2.0 * pixelArc, off);
    float gold = 1.0 - smoothstep(halfWidth, halfWidth + pixelArc, off);
    return mix(mix(colour, vec3(0.02), ink), GOLD, gold);
}

void main() {
    vec3 forward = -vec3(viewMatrix[0][2], viewMatrix[1][2], viewMatrix[2][2]);
    float along = dot(vWorld, forward);
    float inside = along * along - dot(vWorld, vWorld) + 1.0;
    vec3 ground = normalize(vWorld + forward * (-along - sqrt(max(inside, 0.0))));
    vec3 acrossStep = dFdx(ground);
    vec3 upStep = dFdy(ground);
    float pixelArc = max(length(acrossStep), length(upStep));
    if (inside < 0.0) discard;

    int face = 0;
    float best = -2.0;
    for (int f = 0; f < FACES; f++) {
        float facing = dot(ground, faceNormals[f].xyz);
        if (facing > best) {
            best = facing;
            face = f;
        }
    }

    vec3 onFace = ground * (faceNormals[face].w / best) - faceTexel(0, face).xyz;
    float cols = float(latticeCols);
    vec2 weights = vec2(dot(onFace, faceTexel(3, face).xyz), dot(onFace, faceTexel(4, face).xyz));
    if (latticeWarp.w > 0.5) weights = unwarped(weights);
    vec2 onGrid = weights * cols;
    ivec2 cell = nearestOnGrid(onGrid);
    int i = clamp(cell.y, 0, latticeCols);
    int j = clamp(cell.x, 0, latticeCols - i);

    int id = canonicalId(face, i, j);
    uint kind = texelFetch(terrain, ivec2(id % TERRAIN_COLUMNS, id / TERRAIN_COLUMNS), 0).r;
    if (kind >= LAND_KINDS) {
        if (kind == OPEN_SEA) discard;
        gl_FragColor = vec4(terrainColours[kind], 1.0);
        return;
    }

    vec2 offset = onGrid - vec2(cell);
    float stepArc = length(faceTexel(1, face).xyz) / cols;
    vec3 land = terrainColours[kind] * (1.0 + SHADE_JITTER * (2.0 * shadeOf(id) - 1.0));

    int word = id >> 5;
    uvec2 bits = texelFetch(tileCells, ivec2(word % CELL_COLUMNS, word / CELL_COLUMNS), 0).rg;
    uint bit = uint(id & 31);
    if (((bits.x >> bit) & 1u) == 0u) {
        gl_FragColor = vec4(withYourRing(land * (1.0 - CELL_EDGE * cellEdge(offset, stepArc, pixelArc)), ground, pixelArc), 1.0);
        return;
    }

    int texel = int(bits.y + popcount(bits.x & ((1u << bit) - 1u)));
    int owner = int(texelFetch(tileOwners, ivec2(texel % TILE_COLUMNS, texel / TILE_COLUMNS), 0).r);
    if (owner == 0) {
        gl_FragColor = vec4(withYourRing(land * (1.0 - CELL_EDGE * cellEdge(offset, stepArc, pixelArc)), ground, pixelArc), 1.0);
        return;
    }

    int nation = owner - 1;
    vec3 colour = nationFlag(nation, ground, acrossStep, upStep, land);
    colour *= 1.0 - HELD_EDGE * cellEdge(offset, stepArc, pixelArc);
    if (nationCapitals[nation] == texel) {
        float pip = 1.0 - smoothstep(CAPITAL_DOT - 0.04, CAPITAL_DOT, hexReach(offset));
        float ring = 1.0 - smoothstep(CAPITAL_DOT + 0.02, CAPITAL_DOT + 0.06, hexReach(offset));
        colour = mix(colour, vec3(0.1), ring);
        colour = mix(colour, vec3(1.0, 0.86, 0.3), pip);
        float shields = nationShields[nation];
        if (shields > 0.5) colour = shielded(colour, shields, ground, normalize(nationFrames[nation].xyz), pixelArc);
    }
    gl_FragColor = vec4(withYourRing(colour, ground, pixelArc), 1.0);
}
