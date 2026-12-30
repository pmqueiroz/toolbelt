import argparse
import http.client
import json
import os
import sys
import time
from collections import Counter
from datetime import date
from pathlib import Path

HOST, PORT = "127.0.0.1", 3814
MODEL, MODEL_ID, VENDOR, PRODUCT = "ry5088_fun60ultra_8k_dm", 2381, 0x3151, 0x502D
DEFAULT_OUTPUT = Path(__file__).resolve().parent.parent / "dots" / "monsgeek_fun60_ultra.json"
PAGE_DELAY = 0.01
MAX_PASSES = 5

SETTINGS = {
    "version": 143, "rf": 128, "report": 131, "profile": 132, "ledonoff": 133, "debounce": 134,
    "led": 135, "sideled": 136, "option": 137, "sleep": 145, "autoosen": 151,
}
GET_KEYS, GET_MACRO, GET_PICTURE, GET_FN, GET_MAGNETISM = 138, 139, 140, 144, 229
READ_COMMANDS = {*SETTINGS.values(), GET_KEYS, GET_MACRO, GET_PICTURE, GET_FN, GET_MAGNETISM}
MAGNETISM_PAGES = {7: 2, 0: 4, 1: 4, 6: 4, 2: 4, 3: 4, 4: 4, 10: 8, 5: 2, 9: 2, 252: 2, 251: 2}

REPORT_RATES = [8000, 4000, 2000, 1000, 500, 250, 125]
SYSTEMS = {1: "mac", 2: "ios", 3: "android"}
KEY_MODES = {0: "normal", 2: "dks", 3: "mt", 4: "tgl_hold", 5: "tgl_dots", 7: "snap"}
EFFECTS = [
    "LightOff", "LightAlwaysOn", "LightBreath", "LightNeon", "LightWave", "LightRipple", "LightRaindrop",
    "LightSnake", "LightPressAction", "LightConverage", "LightSineWave", "LightKaleidoscope", "LightLineWave",
    "LightUserPicture", "LightLaser", "LightCircleWave", "LightDazzing", "LightRainDown", "LightMeteor",
    "LightPressActionOff", "LightMusicFollow3", "LightScreenColor", "LightMusicFollow2", "LightTrain",
    "LightFireWorks", "LightUserColor",
]
SIDE_EFFECTS = [
    "LightOff", "LightAlwaysOn", "LightBreath", "LightNeon", "LightWave", "LightSnake", "LightMusicFollow2",
]
PRESET_COLORS = ["#ff0000", "#00ff00", "#0000ff", "#ff5500", "#7702ff", "#ffff00", "#ffffff"]
DAZZLE = 7
STORED_WHITE = "#fafffa"

KEY_NAMES = {
    **{4 + i: "KC_" + c for i, c in enumerate("ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")},
    **{58 + i: f"KC_F{i + 1}" for i in range(12)},
    **dict(enumerate("ENT ESC BSPC TAB SPC MINS EQL LBRC RBRC BSLS NUHS SCLN QUOT GRV COMM DOT SLSH CAPS".split(), 40)),
    **dict(enumerate("PSCR SCRL PAUS INS HOME PGUP DEL END PGDN RGHT LEFT DOWN UP".split(), 70)),
    101: "APP",
    **dict(enumerate("LCTL LSFT LALT LGUI RCTL RSFT RALT RGUI".split(), 224)),
}
KEY_NAMES = {code: name if name.startswith("KC_") else "KC_" + name for code, name in KEY_NAMES.items()}

FN_KEY = (10, 1, 0, 0)
BASE_KEYS = {
    1: 41, 2: 43, 3: 57, 4: 225, 5: 224, 7: 30, 8: 20, 9: 4, 13: 31, 14: 26, 15: 22, 16: 29, 17: 227, 19: 32,
    20: 8, 21: 7, 22: 27, 23: 226, 25: 33, 26: 21, 27: 9, 28: 6, 31: 34, 32: 23, 33: 10, 34: 25, 37: 35, 38: 28,
    39: 11, 40: 5, 41: 44, 43: 36, 44: 24, 45: 13, 46: 17, 49: 37, 50: 12, 51: 14, 52: 16, 55: 38, 56: 18, 57: 15,
    58: 54, 61: 39, 62: 19, 63: 51, 64: 55, 65: 230, 67: 45, 68: 47, 69: 52, 70: 56, 73: 46, 74: 48, 76: 229,
    77: 101, 79: 42, 80: 49, 81: 40, 83: 228,
}
FACTORY_BASE = {**{pos: (0, 0, code, 0) for pos, code in BASE_KEYS.items()}, 71: FN_KEY}
FACTORY_FN_SHARED = {
    1: (0, 0, 53, 0), 28: (3, 0, 146, 1), 31: (0, 0, 62, 0), 33: (8, 0, 4, 0), 37: (0, 0, 63, 0),
    39: (8, 0, 4, 1), 45: (8, 0, 4, 2), 50: (0, 0, 73, 0), 51: (8, 0, 4, 3), 52: (3, 0, 226, 0),
    56: (10, 5, 3, 0), 57: (10, 12, 0, 0), 58: (3, 0, 234, 0), 62: (0, 0, 70, 0), 63: (13, 3, 1, 0),
    64: (3, 0, 233, 0), 65: (10, 11, 0, 0), 68: (13, 2, 2, 0), 69: (13, 3, 2, 0), 70: (13, 5, 0, 0),
    74: (13, 2, 1, 0), 79: (0, 0, 76, 0), 80: (13, 5, 1, 0), 81: (13, 1, 0, 0),
}
FACTORY_FN = {
    "win": {
        **FACTORY_FN_SHARED, 7: (0, 0, 58, 0), 13: (0, 0, 59, 0), 17: (10, 3, 0, 0), 19: (0, 0, 60, 0),
        25: (0, 0, 61, 0), 43: (0, 0, 64, 0), 49: (0, 0, 65, 0), 55: (0, 0, 66, 0), 61: (0, 0, 67, 0),
        67: (0, 0, 68, 0), 73: (0, 0, 69, 0),
    },
    "mac": {
        **FACTORY_FN_SHARED, 7: (3, 0, 112, 0), 13: (3, 0, 111, 0), 19: (0, 0, 224, 82), 25: (18, 0, 227, 44),
        43: (3, 0, 182, 0), 49: (3, 0, 205, 0), 55: (3, 0, 181, 0), 61: (3, 0, 226, 0), 67: (3, 0, 234, 0),
        73: (3, 0, 233, 0),
    },
}


class DumpError(Exception):
    pass


def encode_varint(value):
    out = bytearray()
    while value > 127:
        out.append(value & 127 | 128)
        value >>= 7
    out.append(value)
    return bytes(out)


def encode_field(number, value):
    return encode_varint(number << 3 | 2) + encode_varint(len(value)) + value


def decode_message(data):
    fields, i = [], 0

    def varint():
        nonlocal i
        value = shift = 0
        while True:
            byte = data[i]
            i += 1
            value |= (byte & 127) << shift
            shift += 7
            if byte < 128:
                return value

    while i < len(data):
        tag = varint()
        if tag & 7 == 0:
            fields.append((tag >> 3, varint()))
        elif tag & 7 == 2:
            size = varint()
            fields.append((tag >> 3, data[i:i + size]))
            i += size
        else:
            raise DumpError(f"unexpected wire type {tag & 7}")
    return fields


def read_exactly(response, size):
    data = b""
    while len(data) < size:
        chunk = response.read(size - len(data))
        if not chunk:
            raise DumpError("the driver closed the connection early")
        data += chunk
    return data


def call(method, body=b""):
    connection = http.client.HTTPConnection(HOST, PORT, timeout=5)
    headers = {"Content-Type": "application/grpc-web+proto", "X-Grpc-Web": "1"}
    try:
        connection.request("POST", f"/driver.DriverGrpc/{method}", b"\0" + len(body).to_bytes(4, "big") + body, headers)
        response = connection.getresponse()
        header = read_exactly(response, 5)
        if response.status != 200 or header[0] != 0:
            raise DumpError(f"{method} failed: http {response.status}")
        return read_exactly(response, int.from_bytes(header[1:], "big"))
    finally:
        connection.close()


def find_keyboard():
    for number, entry in decode_message(call("watchDevList")):
        if number != 1:
            continue
        for kind, body in decode_message(entry):
            device = dict(decode_message(body)) if kind == 1 else {}
            if (device.get(4), device.get(7), device.get(8)) == (MODEL_ID, VENDOR, PRODUCT):
                return device[3]
    raise DumpError("fun60 ultra not found, is it plugged in by cable?")


def ask(path, *message, size=64):
    if message[0] not in READ_COMMANDS:
        raise DumpError(f"refusing to send non-read command {message[0]}")
    payload = bytes(message).ljust(size, b"\0")
    failure = dict(decode_message(call("sendMsg", encode_field(1, path) + encode_field(2, payload)))).get(1)
    time.sleep(PAGE_DELAY)
    reply = dict(decode_message(call("readMsg", encode_field(1, path))))
    time.sleep(PAGE_DELAY)
    failure = failure or reply.get(1)
    if failure:
        raise DumpError(f"command {message[0]}: {failure.decode(errors='replace')}")
    if len(reply.get(2, b"")) != 64:
        raise DumpError(f"command {message[0]}: unexpected reply size")
    return reply[2]


def capture_setting(path, command):
    reply = ask(path, command)
    if reply[0] != command:
        raise DumpError(f"command {command}: reply belongs to command {reply[0]}")
    return reply


def capture(path):
    def pages(count, message, size=64):
        return b"".join(ask(path, *message(page), size=size) for page in range(count))

    raw = {
        "settings": {name: capture_setting(path, command) for name, command in SETTINGS.items()},
        "profiles": {},
        "fn": {},
        "magnetism": {},
        "lightPictures": {},
        "macros": {},
    }
    for profile in range(4):
        for layer in range(4):
            matrix = pages(8, lambda page: (GET_KEYS, profile, 255, page, layer))
            if layer == 0 or any(matrix):
                raw["profiles"][f"{profile}.{layer}" if layer else str(profile)] = matrix
    for index, system in enumerate(FACTORY_FN):
        for layer in range(2):
            raw["fn"][f"{system}{layer}"] = pages(8, lambda page: (GET_FN, index, layer, 255, page))
    for kind, count in MAGNETISM_PAGES.items():
        raw["magnetism"][str(kind)] = pages(count, lambda page: (GET_MAGNETISM, kind, 1, page), size=8)
    for slot in range(5):
        raw["lightPictures"][str(slot)] = pages(6, lambda page: (GET_PICTURE, slot, 255, page), size=8)
    for macro in used_macros([*raw["profiles"].values(), *raw["fn"].values()]):
        raw["macros"][str(macro)] = pages(4, lambda page: (GET_MACRO, macro, page))
    return raw


def capture_stable(path):
    previous = capture(path)
    for _ in range(MAX_PASSES - 1):
        current = capture(path)
        if current == previous:
            return current
        print("two reads differ, reading again")
        previous = current
    raise DumpError("reads keep differing, leave the keyboard and the driver app alone and try again")


def bindings(matrix):
    return {pos: tuple(matrix[pos * 4:pos * 4 + 4]) for pos in range(len(matrix) // 4)}


def used_macros(matrices):
    return sorted({b[2] for matrix in matrices for b in bindings(matrix).values() if b[0] == 9})


def binding_name(binding):
    if not any(binding):
        return "KC_NO"
    if binding[0] == 0 and all(code in KEY_NAMES for code in binding[1:] if code):
        return "+".join(KEY_NAMES[code] for code in binding[1:] if code)
    if binding[0] == 9:
        return f"MACRO_{binding[2]}"
    if binding == FN_KEY:
        return "FN"
    return "RAW_" + bytes(binding).hex()


def position_name(position):
    return binding_name(FACTORY_BASE[position]) if position in FACTORY_BASE else f"POS_{position}"


def remaps(matrix, factory):
    changed = {}
    for position, binding in bindings(matrix).items():
        name = binding_name(binding)
        if name != binding_name(factory.get(position, (0, 0, 0, 0))):
            changed[position_name(position)] = name
    return changed


def all_remaps(raw):
    found = {}
    for name, matrix in raw["profiles"].items():
        found[f"profile{name}"] = remaps(matrix, {} if "." in name else FACTORY_BASE)
    for name, matrix in raw["fn"].items():
        found[f"fn{name.capitalize()}"] = remaps(matrix, FACTORY_FN[name[:-1]])
    return {name: changed for name, changed in found.items() if changed}


def word(data, index):
    return int.from_bytes(data[index:index + 2], "little")


def travel_steps_per_mm(settings):
    firmware = word(settings["rf"], 1) or word(settings["version"], 7)
    if firmware >= 0x500:
        return 200
    return 100 if firmware >= 0x300 else 10


def decode_magnetism(raw):
    table, steps = raw["magnetism"], travel_steps_per_mm(raw["settings"])

    def describe(position):
        def travel(kind):
            return word(table[kind], position * 2) / steps

        mode = table["7"][position]
        key = {
            "mode": KEY_MODES.get(mode & 127, f"unknown_{mode & 127}"),
            "rapidTrigger": bool(mode & 128),
            "actuationMm": travel("0"),
            "releaseMm": travel("1"),
            "deadZoneMm": travel("6"),
        }
        if key["rapidTrigger"]:
            key |= {"rapidPressMm": travel("2"), "rapidReleaseMm": travel("3")}
        return key

    keys = {position_name(position): describe(position) for position in sorted(FACTORY_BASE)}
    common = json.loads(Counter(json.dumps(key) for key in keys.values()).most_common(1)[0][0])
    exceptions = {name: key for name, key in keys.items() if key != common}
    if exceptions:
        return {"mostKeys": common, "keys": exceptions}
    return {"allKeys": common}


def decode_light(reply, effects, speed):
    effect = effects[reply[1]] if reply[1] < len(effects) else f"unknown_{reply[1]}"
    light = {"effect": effect}
    option, color = reply[4] >> 4, reply[4] & 15
    if effect == "LightUserPicture":
        return light | {"slot": option, "brightness": reply[3], "speed": speed}
    if option:
        light["option"] = option
    rgb = PRESET_COLORS[color] if color < len(PRESET_COLORS) else "#" + reply[5:8].hex()
    light |= {"brightness": reply[3], "speed": speed, "rgb": "#ffffff" if rgb == STORED_WHITE else rgb}
    if color == DAZZLE:
        light["dazzle"] = True
    return light


def decode_settings(settings):
    rate, sleep = settings["report"][2], settings["sleep"]
    return {
        "activeProfile": settings["profile"][1],
        "reportRateHz": REPORT_RATES[rate] if rate < len(REPORT_RATES) else None,
        "debounce": settings["debounce"][1],
        "system": SYSTEMS.get(settings["option"][1], "win"),
        "sleepSeconds": {
            "bluetooth": word(sleep, 8),
            "wireless24": word(sleep, 10),
            "deepBluetooth": word(sleep, 12),
            "deepWireless24": word(sleep, 14),
        },
        "light": decode_light(settings["led"], EFFECTS, 4 - settings["led"][2]),
        "sideLight": decode_light(settings["sideled"], SIDE_EFFECTS, settings["sideled"][2]),
    }


def driver_version():
    package = Path(os.environ.get("LOCALAPPDATA", "")) / "Programs/MonsGeek Driver v4/resources/app/package.json"
    try:
        return "MonsGeek Driver v4 " + json.loads(package.read_text(encoding="utf-8"))["version"]
    except (OSError, KeyError, ValueError):
        return "MonsGeek Driver v4"


def hex_lines(data):
    return [data[i:i + 64].hex() for i in range(0, len(data), 64)]


def build(raw, driver, captured_at):
    version = raw["settings"]["version"]
    matrices = {name: raw[name] for name in ("profiles", "fn", "magnetism", "lightPictures", "macros")}
    return {
        "name": "MonsGeek FUN60 Ultra",
        "model": MODEL,
        "vendorProductId": VENDOR << 16 | PRODUCT,
        "firmware": f"{version[8]:x}.{version[7]:02x}",
        "driver": driver,
        "capturedAt": captured_at,
        "settings": decode_settings(raw["settings"]),
        "magnetism": decode_magnetism(raw),
        "remaps": all_remaps(raw),
        "raw": {
            "settings": {name: reply.hex() for name, reply in raw["settings"].items()},
            **{name: {key: hex_lines(data) for key, data in group.items()} for name, group in matrices.items()},
        },
    }


def write_atomically(path, text):
    temporary = path.with_name(path.name + ".tmp")
    temporary.write_text(text, encoding="utf-8", newline="\n")
    temporary.replace(path)


def main():
    parser = argparse.ArgumentParser(description="save the monsgeek fun60 ultra config, the driver app must be open")
    parser.add_argument("output", nargs="?", type=Path, default=DEFAULT_OUTPUT)
    output = parser.parse_args().output
    try:
        path = find_keyboard()
        print("reading the keyboard until two reads match, takes about 20 seconds")
        raw = capture_stable(path)
        write_atomically(output, json.dumps(build(raw, driver_version(), date.today().isoformat()), indent=2) + "\n")
    except ConnectionRefusedError:
        sys.exit("error: driver not reachable, open monsgeek driver v4 first")
    except (DumpError, OSError, http.client.HTTPException) as error:
        sys.exit(f"error: {error}")
    print(f"saved {output}")


if __name__ == "__main__":
    main()
