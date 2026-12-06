"""按上游 800×800 卡片布局生成随插件分发的 PNG；运行时由 Go 直接发送。"""
import json
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
RESOURCE = ROOT / "internal/rollpig/resource"
CARDS = ROOT / "internal/rollpig/cards"
SIZE = 800
AVATAR = 280
MAX_INLINE_BYTES = 1 << 20


def main():
    CARDS.mkdir(exist_ok=True)
    regular = RESOURCE / "font/可爱字体.ttf"
    fonts = {
        "name": ImageFont.truetype(str(RESOURCE / "font/荆南麦圆体.otf"), 66),
        "description": ImageFont.truetype(str(regular), 32),
        "analysis": ImageFont.truetype(str(regular), 28),
    }
    pigs = json.loads((RESOURCE / "pig.json").read_text())
    for pig in pigs:
        canvas = Image.new("RGB", (SIZE, SIZE), "white")
        drawer = ImageDraw.Draw(canvas)
        def measure(text, font):
            left, top, right, bottom = drawer.textbbox((0, 0), text, font=font)
            return right - left, bottom - top
        lines, current = [], ""
        for char in pig["analysis"]:
            candidate = current + char
            if measure(candidate, fonts["analysis"])[0] > SIZE * .85:
                lines.append(current)
                current = char
            else:
                current = candidate
        if current:
            lines.append(current)
        name_height = measure(pig["name"], fonts["name"])[1]
        desc_height = measure(pig["description"], fonts["description"])[1]
        line_height = int(28 * 1.6)
        height = AVATAR + 20 + name_height + 25 + desc_height + 30 + len(lines) * line_height
        if height > SIZE:
            raise ValueError(f"card content exceeds canvas: {pig['id']}")
        top = (SIZE - height) // 2
        image_path = next((RESOURCE / "image" / (pig["id"] + suffix)
                           for suffix in (".png", ".jpg", ".jpeg", ".webp", ".gif")
                           if (RESOURCE / "image" / (pig["id"] + suffix)).exists()), None)
        if image_path is None:
            raise FileNotFoundError(f"missing pig image: {pig['id']}")
        with Image.open(image_path) as avatar:
            avatar.thumbnail((AVATAR, AVATAR))
            if avatar.size != (AVATAR, AVATAR):
                x, y = avatar.width // 2, avatar.height // 2
                avatar = avatar.crop((x - AVATAR//2, y - AVATAR//2, x + AVATAR//2, y + AVATAR//2))
            canvas.paste(avatar, ((SIZE - AVATAR) // 2, top), avatar if avatar.mode == "RGBA" else None)
        top += AVATAR + 20
        def centered(text, font, top, color, bold=False):
            x = (SIZE - measure(text, font)[0]) // 2
            if bold:
                for dx, dy in ((1,0),(-1,0),(0,1),(0,-1)):
                    drawer.text((x+dx, top+dy), text, font=font, fill=color)
            drawer.text((x, top), text, font=font, fill=color)
        centered(pig["name"], fonts["name"], top, "black", True)
        top += name_height + 25
        centered(pig["description"], fonts["description"], top, (85,85,85))
        top += desc_height + 30
        for line in lines:
            centered(line, fonts["analysis"], top, (51,51,51))
            top += line_height
        target = CARDS / (pig["id"] + ".png")
        canvas.save(target)
        if target.stat().st_size > MAX_INLINE_BYTES:
            raise ValueError(f"card exceeds inline media limit: {target}")
    expected = {pig["id"] for pig in pigs}
    actual = {path.stem for path in CARDS.glob("*.png")}
    if actual != expected:
        raise ValueError(f"card inventory mismatch: {actual ^ expected}")
    print(f"Rendered {len(pigs)} cards")

if __name__ == "__main__":
    main()
