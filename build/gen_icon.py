#!/usr/bin/env python3
"""
生成 pc-migrate 应用图标：
  - 1024x1024 PNG（覆盖 build/appicon.png，给 Wails 自动缩放）
  - 多尺寸 ICO（覆盖 build/windows/icon.ico，给 Windows 资源用）

设计：圆角矩形 + 渐变色（蓝紫 → 青）+ 内部 3 张错位文件 + 上箭头
象征"备份"——多个文件堆叠向上保存。
"""

import os
from PIL import Image, ImageDraw, ImageFilter

OUT_DIR = os.path.dirname(os.path.abspath(__file__))
PNG_PATH = os.path.join(OUT_DIR, "appicon.png")
ICO_PATH = os.path.join(OUT_DIR, "windows", "icon.ico")

SIZE = 1024
CORNER_RADIUS = 225  # iOS / macOS 风格圆角

# 配色
C_BG_TOP = (79, 70, 229)     # #4f46e5  indigo
C_BG_BOT = (6, 182, 212)     # #06b6d4  cyan
C_FILE_FILL = (255, 255, 255, 235)   # 半透明白
C_FILE_EDGE = (255, 255, 255, 255)
C_ARROW_FILL = (255, 255, 255, 255)
C_HIGHLIGHT = (255, 255, 255, 70)    # 顶部高光


def lerp(a, b, t):
    return tuple(int(a[i] + (b[i] - a[i]) * t) for i in range(3))


def make_gradient_bg(size):
    """生成竖直渐变背景（圆角矩形）"""
    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    grad = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    px = grad.load()
    for y in range(size):
        t = y / (size - 1)
        c = lerp(C_BG_TOP, C_BG_BOT, t)
        for x in range(size):
            px[x, y] = (c[0], c[1], c[2], 255)
    # 圆角蒙版
    mask = Image.new("L", (size, size), 0)
    md = ImageDraw.Draw(mask)
    md.rounded_rectangle([(0, 0), (size - 1, size - 1)],
                        radius=CORNER_RADIUS, fill=255)
    img.paste(grad, (0, 0), mask)
    # 顶部高光（让图标更立体）
    overlay = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    od = ImageDraw.Draw(overlay)
    od.rectangle([(0, 0), (size, size // 3)], fill=C_HIGHLIGHT)
    overlay = overlay.filter(ImageFilter.GaussianBlur(80))
    img.alpha_composite(overlay)
    return img


def draw_file(d, x, y, w, h, fill=C_FILE_FILL, edge=C_FILE_EDGE):
    """画一个圆角矩形文件图标（含右上角折角）。"""
    # 主矩形
    d.rounded_rectangle([(x, y), (x + w, y + h)],
                       radius=int(h * 0.12), fill=fill)
    # 右上角折角（小三角）
    fold = int(h * 0.22)
    d.polygon([
        (x + w - fold, y),
        (x + w, y + fold),
        (x + w - fold, y + fold),
    ], fill=(255, 255, 255, 110))
    # 折角折线
    d.line([(x + w - fold, y), (x + w, y + fold)], fill=edge, width=4)
    # 几条"内容线"
    line_x1 = x + int(w * 0.18)
    line_x2 = x + int(w * 0.7)
    line_y = y + int(h * 0.55)
    d.line([(line_x1, line_y), (line_x2, line_y)], fill=(79, 70, 229, 100), width=8)
    line_y2 = y + int(h * 0.72)
    d.line([(line_x1, line_y2), (line_x2 - 40, line_y2)], fill=(79, 70, 229, 100), width=8)


def draw_arrow(d, cx, top, height, width, fill=C_ARROW_FILL):
    """画向上的实心箭头。"""
    head_h = height * 0.42
    body_w = width * 0.34
    # 三角形头部
    d.polygon([
        (cx, top),
        (cx - width / 2, top + head_h),
        (cx - body_w / 2, top + head_h),
        (cx - body_w / 2, top + height),
        (cx + body_w / 2, top + height),
        (cx + body_w / 2, top + head_h),
        (cx + width / 2, top + head_h),
    ], fill=fill)


def make_icon():
    bg = make_gradient_bg(SIZE)
    d = ImageDraw.Draw(bg)

    # 3 张错位文件（左下倾斜堆叠）
    file_w = int(SIZE * 0.42)
    file_h = int(SIZE * 0.30)
    cx = SIZE // 2
    cy = SIZE // 2 + int(SIZE * 0.05)

    # 后层两张（暗一点，让前层突出）
    back_alpha = 170
    d_back = ImageDraw.Draw(bg, "RGBA")
    back_fill = (255, 255, 255, back_alpha)
    # 后层 1
    draw_file(d_back,
              cx - file_w // 2 + int(SIZE * 0.10),
              cy - file_h // 2 - int(SIZE * 0.06),
              file_w, file_h, fill=back_fill)
    # 后层 2
    draw_file(d_back,
              cx - file_w // 2 - int(SIZE * 0.05),
              cy - file_h // 2 + int(SIZE * 0.04),
              file_w, file_h, fill=back_fill)
    # 前层（主文件）
    draw_file(d_back,
              cx - file_w // 2,
              cy - file_h // 2,
              file_w, file_h, fill=(255, 255, 255, 235))

    # 上箭头（位于文件堆叠上方）
    arrow_cx = cx
    arrow_top = cy - file_h // 2 - int(SIZE * 0.20)
    draw_arrow(d_back, arrow_cx, arrow_top, int(SIZE * 0.16), int(SIZE * 0.22))

    # 整体下移一点，让箭头呼吸
    final = Image.new("RGBA", (SIZE, SIZE), (0, 0, 0, 0))
    final.paste(bg, (0, int(SIZE * 0.02)))
    return final


def save_png_ico(img):
    img.save(PNG_PATH, "PNG", optimize=True)
    print(f"PNG  -> {PNG_PATH}  ({os.path.getsize(PNG_PATH)} bytes)")

    # ICO 多尺寸（PIL 的 ICO save 接受 (w, h) tuple 列表）
    sizes = [(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)]
    base = img.convert("RGBA")
    base.save(ICO_PATH, format="ICO", sizes=sizes)
    print(f"ICO  -> {ICO_PATH}  ({os.path.getsize(ICO_PATH)} bytes)")


if __name__ == "__main__":
    icon = make_icon()
    save_png_ico(icon)
    print("OK")