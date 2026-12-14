uniform sampler2D atlasTexture;
uniform vec2 atlasTextureSize;
uniform float flagPaint;
uniform float pixelRatio;
uniform float shieldMost;
uniform sampler2D shieldMarks;
uniform vec2 shieldCells;
uniform float time;
uniform float pulseTime;

flat in vec4 vRegionVector;
flat in float vSpriteSize;
flat in float vShield;
flat in float vPulse;
flat in float vHighlit;
flat in float vSeed;
flat in float vReach;
flat in float vAcross;

varying float vHover;
varying float vGlow;
varying float vScorch;
varying float vFortify;

const float HIGHLIGHT_LIFT = 0.2;
const float HIGHLIGHT_FLOOR = 0.35;

// Must match MISSION_COLOUR in borderLines.ts and --mission in tokens.css.
const vec3 MISSION = vec3(0.784, 0.341, 0.298);
const float MISSION_RING_PX = 2.5;

// A tile a live virus infects, drawn as the bonus's icon: its flag in a --virus membrane, stalks with pods past it, over
// the tiles next to it, turning, the pods beating in turn. So a defender sees what to take back. Sizes are in the
// flag's radius.
const vec3 VIRUS = vec3(0.608, 0.302, 0.878);
const vec3 VIRUS_LIGHT = vec3(0.827, 0.651, 1.0);
const vec3 VIRUS_DARK = vec3(0.23, 0.07, 0.34);
const float VIRUS_MEMBRANE = 0.16;
const float VIRUS_PODS = 8.0;
const float VIRUS_POD_AT = 1.45;
const float VIRUS_POD = 0.27;
const float VIRUS_STALK = 0.08;
const float VIRUS_TURN = 0.3;
const float VIRUS_BEAT = 3.5;

// A mine of the page's flag, which only its players see: a dark dome over the flag, its rim in --mine, four studs and a
// red light. Still, so a mine keeps no frame drawing. Sizes are in the tile's radius of 0.5.
const vec3 MINE = vec3(0.373, 0.455, 0.196);
const vec3 MINE_DARK = vec3(0.09, 0.11, 0.07);
const vec3 MINE_LIGHT = vec3(1.0, 0.33, 0.2);
const float MINE_BODY = 0.25;
const float MINE_RIM = 0.19;
const float MINE_STUD_AT = 0.31;
const float MINE_STUD = 0.055;
const float MINE_LIT = 0.07;
// On a shielded tile the mine steps down to the shield's tip as the count fades in, half its size, so both read. Its
// light grows there: at that size it is what says "mine".
const vec2 MINE_FOOT = vec2(0.0, 0.34);
const float MINE_FOOT_SIZE = 0.5;
const float MINE_FOOT_LIT = 0.1;

// A trap of the page's flag, which only its players see: an open set of steel jaws, their teeth in, on two hinges, round
// a --trap plate on a white face. Still, as the mine. On a shielded tile it steps down to the shield's tip as the mine does, and its plate
// grows there, as at that size it is what says "trap".
const vec3 TRAP = vec3(0.910, 0.525, 0.165);
const vec3 TRAP_STEEL = vec3(0.70, 0.74, 0.79);
const vec3 TRAP_DARK = vec3(0.05, 0.06, 0.08);
const vec3 TRAP_FACE = vec3(1.0);
const float TRAP_OUTER = 0.25;
const float TRAP_ROOT = 0.19;
const float TRAP_TIP = 0.12;
const float TRAP_TEETH = 10.0;
const float TRAP_OUTLINE = 0.03;
const float TRAP_HINGE = 0.05;
const float TRAP_PLATE = 0.065;
const float TRAP_FOOT_PLATE = 0.11;

// A mine and a trap on one tile stand side by side, the mine on the left, each smaller, at the shield's tip too.
const float PAIR_SIZE = 0.7;
const float PAIR_APART = 0.21;

// A capital still standing: a crown on the top of the tile, drawn last, over its flag, its shield and every ring.
const vec2 CROWN_AT = vec2(0.0, -0.34);
const float CROWN_SIZE = 0.4;

// A tile outlined (marked(128.0), tileField.ts's setOutlineMarks): a --gold ring on its rim with an ink line inside it,
// under its shield, so a count over it stays whole. In CSS pixels, at least OUTLINE_LEAST of the tile and at most
// OUTLINE_MOST, so a small tile keeps its flag.
const vec3 OUTLINE_GOLD = vec3(1.0, 0.788, 0.235);
const vec3 OUTLINE_INK = vec3(0.02);
const float OUTLINE_RING_PX = 3.0;
const float OUTLINE_INK_PX = 1.0;
const float OUTLINE_LEAST = 0.06;
const float OUTLINE_MOST = 0.2;

// A tile at stake in a clash (marked(256.0), tileField.ts's setStakeMarks): its flag kept, a --gold ring on its rim
// over an ink line, beating, and a band of light that sweeps across the screen over every tile at stake. Not a battle's
// --war: a clash is not a world battle. A bet's epicentre (marked(512.0)) wears a target at its centre.
const vec3 STAKE_GOLD = vec3(1.0, 0.788, 0.235);
const vec3 STAKE_INK = vec3(0.02);
const float STAKE_RING_PX = 2.5;
// The ring's width in the tile's size: a small tile keeps its flag.
const float STAKE_LEAST = 0.05;
const float STAKE_MOST = 0.13;
const float STAKE_BEAT_SECONDS = 0.9;
const float STAKE_SWEEP_SECONDS = 2.6;
const float STAKE_SWEEP_WIDTH = 0.35;
const float EPICENTRE_DOT = 0.12;
const float EPICENTRE_RING = 0.2;

bool marked(float bit) {
    return mod(floor(vPulse / bit), 2.0) > 0.5;
}

#include ../flagFrame.glsl;
#include ../effectColours.glsl;

vec2 atlasUVof(vec4 region, vec2 uv) {
    return frameUVof(atlasFrameOf(region), uv);
}

vec4 ownColour(vec2 coordinates) {
    if (vRegionVector.z == 0.0 || vRegionVector.w == 0.0) {
        return vec4(1.0, 1.0, 1.0, vHover > 0.5 ? 0.6 : 0.3);
    }

    float regionAspect = vRegionVector.z / vRegionVector.w;
    vec2 uv = coordinates + vec2(0.5);
    if (regionAspect > 1.0) {
        uv.x = (uv.x - 0.5) / regionAspect + 0.5;
    } else {
        uv.y = (uv.y - 0.5) * regionAspect + 0.5;
    }
    uv.y = 1.0 - uv.y;

    vec3 flag = onWhite(texture2D(atlasTexture, atlasUVof(vRegionVector, uv)));
    return vec4(flag, vHover > 0.5 ? 1.0 : 0.7);
}

vec4 shieldMark(float cell, vec2 coordinates) {
    vec2 at = vec2(mod(cell, shieldCells.x), floor(cell / shieldCells.x)) + coordinates + 0.5;
    return texture(shieldMarks, vec2(at.x / shieldCells.x, 1.0 - at.y / shieldCells.y));
}

float countShown() {
    return smoothstep(16.0, 22.0, vSpriteSize / pixelRatio);
}

vec4 shielded(vec4 colour, vec2 coordinates) {
    float count = clamp(floor(vShield + 0.5), 1.0, shieldMost);
    vec4 mark = mix(shieldMark(0.0, coordinates), shieldMark(count, coordinates), countShown());

    float cover = mark.a * (1.0 - flagPaint);
    return vec4(mix(colour.rgb, mark.rgb, cover), mix(colour.a, 1.0, cover));
}

vec4 crowned(vec4 colour, vec2 coordinates, float shown) {
    vec2 at = (coordinates - CROWN_AT) / CROWN_SIZE;
    // Sampled on every fragment: a texture read inside a branch has no gradient on the box's edge, and drew its frame.
    vec4 mark = shieldMark(shieldMost + 1.0, at);
    float inside = step(max(abs(at.x), abs(at.y)), 0.5);
    float cover = mark.a * shown * inside;
    return vec4(mix(colour.rgb, mark.rgb, cover), mix(colour.a, 1.0, cover));
}

vec4 outlined(vec4 colour, vec2 coordinates, float shown) {
    float pixel = 1.0 / vSpriteSize;
    float r = length(coordinates);
    float gold = 0.5 - clamp(OUTLINE_RING_PX * pixelRatio * pixel, OUTLINE_LEAST, OUTLINE_MOST);
    float ink = gold - OUTLINE_INK_PX * pixelRatio * pixel;
    float ring = smoothstep(gold - pixel, gold + pixel, r) * (1.0 - smoothstep(0.5 - pixel, 0.5, r));
    float line = smoothstep(ink - pixel, ink + pixel, r) * (1.0 - smoothstep(gold - pixel, gold + pixel, r));
    vec3 rgb = mix(mix(colour.rgb, OUTLINE_INK, line * shown), OUTLINE_GOLD, ring * shown);
    return vec4(rgb, max(colour.a, max(ring, line) * shown));
}

vec4 staked(vec4 colour, vec2 coordinates, float shown) {
    float pixel = 1.0 / vSpriteSize;
    float beat = 0.5 + 0.5 * sin(pulseTime * 6.2831853 / STAKE_BEAT_SECONDS);
    float r = length(coordinates);
    float width = clamp(STAKE_RING_PX * pixelRatio * pixel * (0.7 + 0.6 * beat), STAKE_LEAST, STAKE_MOST);
    float gold = 0.5 - width;
    float ink = gold - OUTLINE_INK_PX * pixelRatio * pixel;
    float ring = smoothstep(gold - pixel, gold + pixel, r) * (1.0 - smoothstep(0.5 - pixel, 0.5, r));
    float line = smoothstep(ink - pixel, ink + pixel, r) * (1.0 - smoothstep(gold - pixel, gold + pixel, r));

    // The band runs from the bottom left of the screen to the top right, then waits off screen.
    float front = mod(pulseTime / STAKE_SWEEP_SECONDS, 1.0) * 6.0 - 2.5;
    float sweep = 1.0 - smoothstep(0.0, STAKE_SWEEP_WIDTH, abs(vAcross + (coordinates.x - coordinates.y) * pixel * 8.0 - front));

    vec3 rgb = mix(colour.rgb, vec3(1.0), sweep * 0.55 * shown);
    rgb = mix(rgb, STAKE_INK, line * shown);
    rgb = mix(rgb, mix(STAKE_GOLD, vec3(1.0), sweep * 0.6), ring * shown);
    return vec4(rgb, max(colour.a, max(ring, line) * shown));
}

vec4 epicentre(vec4 colour, vec2 coordinates, float shown) {
    float pixel = 1.0 / vSpriteSize;
    float r = length(coordinates);
    float dot = 1.0 - smoothstep(EPICENTRE_DOT - pixel, EPICENTRE_DOT + pixel, r);
    float ring = 1.0 - smoothstep(EPICENTRE_RING - pixel, EPICENTRE_RING + pixel, r);
    vec3 rgb = mix(colour.rgb, STAKE_INK, ring * shown);
    rgb = mix(rgb, vec3(1.0), dot * shown);
    return vec4(rgb, max(colour.a, ring * shown));
}

// A mine at its place on the tile and at its size: `foot` is how far it stepped down to a shield's tip.
vec4 mined(vec4 colour, vec2 tile, float shown, vec2 at, float size, float foot) {
    vec2 coordinates = (tile - at) / size;
    float pixel = 1.0 / (vSpriteSize * size);
    float r = length(coordinates);
    float body = 1.0 - smoothstep(MINE_BODY - pixel, MINE_BODY + pixel, r);
    float rim = smoothstep(MINE_RIM - pixel, MINE_RIM + pixel, r) * body;
    float studs = 0.0;
    for (int i = 0; i < 4; i++) {
        float angle = float(i) * 1.5707963 + 0.7853982;
        vec2 at = vec2(cos(angle), sin(angle)) * MINE_STUD_AT;
        studs = max(studs, 1.0 - smoothstep(MINE_STUD - pixel, MINE_STUD + pixel, length(coordinates - at)));
    }
    float light = mix(MINE_LIT, MINE_FOOT_LIT, foot);
    float lit = 1.0 - smoothstep(light - pixel, light + pixel, r);
    float dark = max(body, studs) * shown;
    vec3 rgb = mix(colour.rgb, MINE_DARK, dark);
    rgb = mix(rgb, MINE, rim * shown);
    rgb = mix(rgb, MINE_LIGHT, lit * shown);
    return vec4(rgb, max(colour.a, dark));
}

// A trap at its place on the tile and at its size, as a mine.
vec4 trapped(vec4 colour, vec2 tile, float shown, vec2 at, float size, float foot) {
    vec2 coordinates = (tile - at) / size;
    float pixel = 1.0 / (vSpriteSize * size);
    float r = length(coordinates);
    float tooth = abs(fract(atan(coordinates.y, coordinates.x) / 6.2831853 * TRAP_TEETH) - 0.5) * 2.0;
    float inner = mix(TRAP_TIP, TRAP_ROOT, tooth);
    float jaws = smoothstep(inner - pixel, inner + pixel, r) * (1.0 - smoothstep(TRAP_OUTER - pixel, TRAP_OUTER + pixel, r));
    float outlined = smoothstep(inner - TRAP_OUTLINE - pixel, inner - TRAP_OUTLINE + pixel, r)
        * (1.0 - smoothstep(TRAP_OUTER + TRAP_OUTLINE - pixel, TRAP_OUTER + TRAP_OUTLINE + pixel, r));
    vec2 side = vec2(abs(coordinates.x), coordinates.y);
    float hinge = 1.0 - smoothstep(TRAP_HINGE - pixel, TRAP_HINGE + pixel, length(side - vec2(TRAP_OUTER, 0.0)));
    float plateSize = mix(TRAP_PLATE, TRAP_FOOT_PLATE, foot);
    float plate = 1.0 - smoothstep(plateSize - pixel, plateSize + pixel, r);
    float plateRim = 1.0 - smoothstep(plateSize + TRAP_OUTLINE - pixel, plateSize + TRAP_OUTLINE + pixel, r);
    float face = (1.0 - smoothstep(inner - TRAP_OUTLINE - pixel, inner - TRAP_OUTLINE + pixel, r)) * shown;
    float dark = max(max(outlined, hinge), plateRim) * shown;
    vec3 rgb = mix(colour.rgb, TRAP_FACE, face);
    rgb = mix(rgb, TRAP_DARK, dark);
    rgb = mix(rgb, TRAP_STEEL, jaws * shown);
    rgb = mix(rgb, TRAP, plate * shown);
    return vec4(rgb, max(colour.a, max(dark, face)));
}

// Everything a tile shows, in a disc of radius 0.5.
vec4 tileColour(vec2 coordinates, float shown) {
    vec4 colour = shown > 0.0 ? ownColour(coordinates) : vec4(0.0);
    colour.a *= shown;

    if (vHighlit > 0.5) colour = vec4(mix(colour.rgb, vec3(1.0), HIGHLIGHT_LIFT), max(colour.a, HIGHLIGHT_FLOOR * shown));

    if (marked(128.0)) colour = outlined(colour, coordinates, shown);

    if (marked(256.0)) colour = staked(colour, coordinates, shown);

    if (vShield > 0.5) colour = shielded(colour, coordinates);

    if (marked(512.0)) colour = epicentre(colour, coordinates, shown);

    colour = scorched(colour, vScorch * shown);

    float aimed = marked(4.0) ? shown * smoothstep(10.0, 16.0, vSpriteSize / pixelRatio) : 0.0;
    if (aimed > 0.0) {
        float pixel = 1.0 / vSpriteSize;
        float inner = 0.5 - pixel - max(MISSION_RING_PX * pixelRatio * pixel, 0.06);
        float r = length(coordinates);
        float ring = smoothstep(inner - pixel, inner + pixel, r) * (1.0 - smoothstep(0.5 - 2.0 * pixel, 0.5, r));
        colour.rgb = mix(colour.rgb, MISSION, ring * aimed);
        colour.a = max(colour.a, ring * aimed);
    }

    float rings = mod(vPulse, 4.0);
    if (rings > 0.5) {
        float beat = 0.5 + 0.5 * sin(pulseTime * 6.2831853 / 1.1);
        float r = length(coordinates);
        float ring = smoothstep(0.31, 0.38, r) * (1.0 - smoothstep(0.46, 0.5, r));
        vec3 gold = vec3(1.0, 0.8, 0.22);
        vec3 tint = mod(rings, 2.0) > 0.5 ? gold : vec3(1.0);
        colour.rgb = mix(colour.rgb, tint, ring * (0.5 + 0.5 * beat));
        colour.a = max(colour.a, ring * (0.6 + 0.4 * beat));
    }

    colour = steeled(colour, vFortify * shown);
    colour = heated(colour, vGlow * shown);

    if (marked(32.0) || marked(64.0)) {
        float foot = vShield > 0.5 ? countShown() : 0.0;
        float pair = marked(32.0) && marked(64.0) ? 1.0 : 0.0;
        float size = mix(1.0, MINE_FOOT_SIZE, foot) * mix(1.0, PAIR_SIZE, pair);
        vec2 at = MINE_FOOT * foot;
        vec2 apart = vec2(PAIR_APART * mix(1.0, MINE_FOOT_SIZE, foot) * pair, 0.0);
        if (marked(32.0)) colour = mined(colour, coordinates, shown, at - apart, size, foot);
        if (marked(64.0)) colour = trapped(colour, coordinates, shown, at + apart, size, foot);
    }

    float capital = marked(8.0) ? shown * smoothstep(10.0, 16.0, vSpriteSize / pixelRatio) : 0.0;
    if (capital > 0.0) colour = crowned(colour, coordinates, capital);

    return colour;
}

// The flag in its membrane, and the stalks and pods past it. A tile too small for them is washed in --virus alone.
vec4 infected(vec2 coordinates, float shown) {
    float detail = smoothstep(1.0, 1.4, vReach);
    float pixel = 1.0 / vSpriteSize;
    float flag = 0.5 / vReach;
    float r = length(coordinates);
    float angle = atan(coordinates.y, coordinates.x) + vSeed + time * VIRUS_TURN;

    float edge = flag * (1.0 + 0.015 * detail * sin(angle * 9.0 + time * 2.0));
    if (r <= edge) {
        vec4 colour = tileColour(coordinates * (0.5 / edge), shown);
        float membrane = smoothstep(edge * (1.0 - VIRUS_MEMBRANE) - pixel, edge * (1.0 - VIRUS_MEMBRANE) + pixel, r);
        float wash = 0.18 + 0.1 * sin(time * 2.0 + vSeed);
        colour.rgb = mix(colour.rgb, VIRUS, mix(0.55, wash, detail));
        colour.rgb = mix(colour.rgb, mix(VIRUS, VIRUS_DARK, smoothstep(edge - 2.5 * pixel, edge, r)), membrane * detail);
        colour.a = max(colour.a, mix(0.9, membrane, detail) * shown);
        return colour;
    }

    float sector = 6.2831853 / VIRUS_PODS;
    float k = floor(angle / sector + 0.5);
    float off = angle - k * sector;
    vec2 local = vec2(cos(off), sin(off)) * r / flag;
    float pod = VIRUS_POD * (1.0 + 0.2 * sin(time * VIRUS_BEAT - k * 0.8 + vSeed));
    float fromPod = length(local - vec2(VIRUS_POD_AT, 0.0));
    float unit = pixel / flag;

    // Hard edges: a pod's soft edge would write the depth of a pixel it hardly covers, over the tile next to it.
    bool inPod = fromPod < pod;
    bool inStalk = abs(local.y) < VIRUS_STALK && local.x < VIRUS_POD_AT;
    if (!(inPod || inStalk) || detail * shown < 0.5) discard;

    vec3 podColour = mix(VIRUS_LIGHT, VIRUS, smoothstep(pod * 0.3, pod * 0.8, fromPod));
    podColour = mix(podColour, VIRUS_DARK, smoothstep(pod - 2.5 * unit, pod - unit, fromPod));
    vec3 stalkColour = mix(VIRUS, VIRUS_DARK, smoothstep(VIRUS_STALK - 2.0 * unit, VIRUS_STALK, abs(local.y)));
    return vec4(inPod ? podColour : stalkColour, 1.0);
}

void main() {
    vec2 coordinates = gl_PointCoord - vec2(0.5);
    if (length(coordinates) > 0.5) discard;

    // The territory layer under the tiles paints the flags and the effects as the tiles fade out.
    float shown = 1.0 - flagPaint;
    gl_FragColor = marked(16.0) ? infected(coordinates, shown) : tileColour(coordinates, shown);
}
