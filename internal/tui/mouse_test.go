package tui

import "testing"

func TestDecodeMouseSeq(t *testing.T) {
	k, ok := decodeSeq([]byte("\x1b[<0;12;5M"))
	if !ok {
		t.Fatal("decodeSeq 未识别 SGR 鼠标点击")
	}
	if k.name != "mouse" || k.button != 0 || k.x != 12 || k.y != 5 || k.release {
		t.Fatalf("解析结果异常: %+v", k)
	}

	k, ok = decodeSeq([]byte("\x1b[<65;1;2M"))
	if !ok || k.button != 65 {
		t.Fatalf("未识别滚轮事件: %+v", k)
	}

	if _, ok := decodeSeq([]byte("\x1b[<0;12;5m")); !ok {
		t.Fatal("未识别鼠标释放事件")
	}
}

func TestTabHit(t *testing.T) {
	oldColor := colorOn
	colorOn = true
	defer func() { colorOn = oldColor }()

	a := &app{width: 80, height: 24}
	x := 0
	for i := range tabNames {
		if got, ok := a.tabAt(x); !ok || got != i {
			t.Fatalf("tabAt(%d) = %d,%v, want %d", x, got, ok, i)
		}
		x += visibleWidth(a.tabLabels()[i]) + 1
	}
}

func TestMouseSelectRow(t *testing.T) {
	a := &app{
		width:  80,
		height: 24,
		tab:    1,
		log:    newLogBuffer(10),
	}
	a.managers = []managerRow{{name: "pyenv"}, {name: "nvm"}, {name: "rust"}}
	a.scroll[1] = 0

	// 工具页列表从正文第 3 行开始，点击第一行。
	a.mouseBody(2, a.bodyTop()+3)
	if a.sel[1] != 0 {
		t.Fatalf("sel[1] = %d, want 0", a.sel[1])
	}
	a.mouseBody(2, a.bodyTop()+4)
	if a.sel[1] != 1 {
		t.Fatalf("sel[1] = %d, want 1", a.sel[1])
	}
	// 再次点击同一行视为双击，打开操作菜单。
	a.mouseBody(2, a.bodyTop()+4)
	if a.menu == nil {
		t.Fatal("双击未打开工具操作菜单")
	}
}
