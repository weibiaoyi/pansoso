package captcha

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	mrand "math/rand"
	"strconv"
	"time"

	"pansoso/pkg/cache"
)

// 滑块拼图验证码：服务端出题（缺口 x 只存服务端），标准库画 PNG，答案一次性消费。
// 前端拿到背景图 + 拼图块 + 缺口纵坐标 y（y 非答案，可下发），拖动后提交 x 由服务端比对。

const (
	bgW    = 280 // 背景宽
	bgH    = 130 // 背景高
	pieceS = 44  // 拼图块边长
	// 缺口 x 可拖范围：留出左侧起点区，避免一加载就停在答案上
	minX = 120
	maxX = bgW - pieceS - 10
	minY = 16
	maxY = bgH - pieceS - 16
	// 前端拖动位置与真实缺口的容差（像素）
	tolerance = 5
)

// challenge 一次验证的全部状态（Seed 保证 bg/piece 两次取图渲染一致）
type challenge struct {
	Seed int64
	X, Y int
}

func key(id string) string { return "captcha:" + id }

// New 生成新挑战：返回 id 与缺口纵坐标 y（前端定位拼图块用）
func New() (id string, y int, ok bool) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", 0, false
	}
	id = hex.EncodeToString(b)
	rng := mrand.New(mrand.NewSource(time.Now().UnixNano()))
	ch := challenge{
		Seed: rng.Int63(),
		X:    minX + rng.Intn(maxX-minX+1),
		Y:    minY + rng.Intn(maxY-minY+1),
	}
	cache.Set(key(id), ch, 2*time.Minute)
	return id, ch.Y, true
}

// Image 取挑战图片；piece=false 返回带缺口的背景，true 返回拼图块（含透明区）
func Image(id string, piece bool) ([]byte, bool) {
	v, found := cache.Get(key(id))
	if !found {
		return nil, false
	}
	ch, ok := v.(challenge)
	if !ok {
		return nil, false
	}
	bg := renderBG(ch.Seed)
	if piece {
		return encode(cutPiece(bg, ch.X, ch.Y))
	}
	drawGap(bg, ch.X, ch.Y)
	return encode(bg)
}

// Verify 核验拖动位置：一次性消费（无论对错，防重放爆破）
func Verify(id string, x int) bool {
	if id == "" || x < 0 {
		return false
	}
	v, found := cache.Get(key(id))
	if !found {
		return false
	}
	cache.Delete(key(id)) // 用后即焚
	ch, ok := v.(challenge)
	if !ok {
		return false
	}
	d := x - ch.X
	if d < 0 {
		d = -d
	}
	return d <= tolerance
}

// ---- 绘图（纯标准库）----

func renderBG(seed int64) *image.RGBA {
	rng := mrand.New(mrand.NewSource(seed))
	img := image.NewRGBA(image.Rect(0, 0, bgW, bgH))

	// 对角线双色渐变打底
	c1 := color.RGBA{uint8(rng.Intn(200)), uint8(rng.Intn(200)), uint8(rng.Intn(220)), 255}
	c2 := color.RGBA{uint8(rng.Intn(120)), uint8(rng.Intn(120)), uint8(140 + rng.Intn(100)), 255}
	for y := 0; y < bgH; y++ {
		for x := 0; x < bgW; x++ {
			t := float32(x+y) / float32(bgW+bgH)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(int(c1.R) + int(float32(int(c2.R)-int(c1.R))*t)),
				G: uint8(int(c1.G) + int(float32(int(c2.G)-int(c1.G))*t)),
				B: uint8(int(c1.B) + int(float32(int(c2.B)-int(c1.B))*t)),
				A: 255,
			})
		}
	}
	// 随机半透明圆斑做纹理（增加机器识别难度）
	for i := 0; i < 8; i++ {
		cx, cy := rng.Intn(bgW), rng.Intn(bgH)
		rad := 18 + rng.Intn(30)
		overlayCircle(img, cx, cy, rad, 0.18)
	}
	return img
}

func overlayCircle(img *image.RGBA, cx, cy, rad int, alpha float32) {
	for y := cy - rad; y <= cy+rad; y++ {
		for x := cx - rad; x <= cx+rad; x++ {
			if x < 0 || x >= bgW || y < 0 || y >= bgH {
				continue
			}
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy > rad*rad {
				continue
			}
			mixPixel(img, x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255}, alpha)
		}
	}
}

// drawGap 在背景上抠出缺口：整体压暗 + 亮色描边（肉眼可辨，脚本需图像识别）
func drawGap(img *image.RGBA, x, y int) {
	dark := color.RGBA{R: 20, G: 24, B: 32, A: 255}
	for py := y; py < y+pieceS; py++ {
		for px := x; px < x+pieceS; px++ {
			mixPixel(img, px, py, dark, 0.45)
		}
	}
	edge := color.RGBA{R: 245, G: 245, B: 245, A: 255}
	for i := 0; i < 2; i++ {
		for p := 0; p < pieceS; p++ {
			mixPixel(img, x+p, y+i, edge, 0.75)          // 上
			mixPixel(img, x+p, y+pieceS-1-i, edge, 0.75) // 下
			mixPixel(img, x+i, y+p, edge, 0.75)          // 左
			mixPixel(img, x+pieceS-1-i, y+p, edge, 0.75) // 右
		}
	}
}

// cutPiece 从原图抠出拼图块（含 alpha），加亮边便于与缺口对位
func cutPiece(bg *image.RGBA, x, y int) *image.NRGBA {
	piece := image.NewNRGBA(image.Rect(0, 0, pieceS, pieceS))
	for py := 0; py < pieceS; py++ {
		for px := 0; px < pieceS; px++ {
			r, g, b, _ := bg.At(x+px, y+py).RGBA()
			piece.SetNRGBA(px, py, color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 255})
		}
	}
	edge := color.NRGBA{R: 250, G: 250, B: 250, A: 255}
	for i := 0; i < 2; i++ {
		for p := 0; p < pieceS; p++ {
			piece.SetNRGBA(p, i, edge)
			piece.SetNRGBA(p, pieceS-1-i, edge)
			piece.SetNRGBA(i, p, edge)
			piece.SetNRGBA(pieceS-1-i, p, edge)
		}
	}
	return piece
}

func mixPixel(img *image.RGBA, x, y int, c color.RGBA, alpha float32) {
	if x < 0 || x >= bgW || y < 0 || y >= bgH {
		return
	}
	o := img.PixOffset(x, y)
	img.Pix[o] = uint8(float32(img.Pix[o])*(1-alpha) + float32(c.R)*alpha)
	img.Pix[o+1] = uint8(float32(img.Pix[o+1])*(1-alpha) + float32(c.G)*alpha)
	img.Pix[o+2] = uint8(float32(img.Pix[o+2])*(1-alpha) + float32(c.B)*alpha)
	img.Pix[o+3] = 255
}

func encode(img image.Image) ([]byte, bool) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}

// ParseX 前端提交的 slider_x 解析（防御：范围外直接判失败）
func ParseX(s string) int {
	x, err := strconv.Atoi(s)
	if err != nil || x < 0 || x > bgW {
		return -1
	}
	return x
}
