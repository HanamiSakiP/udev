package tui

import "time"

// 鼠标支持：点击标签页、列表行、菜单项与确认按钮，滚轮用于滚动。

const mouseWheelUp = 64

func (a *app) frameHeight() int {
	h := a.height
	if h < 8 {
		h = 8
	}
	return h
}

// bodyTop 返回正文第一行在整屏中的行号（0 基）。
func (a *app) bodyTop() int { return 3 }

func (a *app) bodyHeight() int {
	h := a.frameHeight() - 6
	if h < 1 {
		h = 1
	}
	return h
}

// handleMouse 处理左键点击与滚轮事件。
func (a *app) handleMouse(k key) {
	if k.name != "mouse" || k.release {
		return
	}
	if k.button&mouseWheelUp == mouseWheelUp {
		a.mouseWheel(k.button&1 == 1)
		return
	}
	if k.button&3 != 0 { // 目前只响应左键
		return
	}
	x, y := k.x-1, k.y-1

	switch {
	case a.confirm != nil:
		a.mouseConfirm(x, y)
	case a.showHelp:
		a.showHelp = false
	case y == 1:
		if idx, ok := a.tabAt(x); ok {
			a.tab = idx
		}
	case a.menu != nil:
		a.mouseMenu(x, y)
	case a.showLog:
		a.mouseLog(x, y)
	default:
		a.mouseBody(x, y)
	}
}

func (a *app) mouseWheel(down bool) {
	switch {
	case a.confirm != nil:
		return
	case a.menu != nil:
		delta := 1
		if !down {
			delta = -1
		}
		a.menu.sel = clamp(a.menu.sel+delta, 0, len(a.menu.items)-1)
	case a.showHelp:
		return
	case a.showLog:
		if down {
			if a.logOffset > 0 {
				a.logOffset--
			}
		} else {
			a.logOffset++
		}
	case a.tab == 0 || a.tab == 5:
		if down {
			a.scrollBy(3)
		} else {
			a.scrollBy(-3)
		}
	default:
		if down {
			a.move(3)
		} else {
			a.move(-3)
		}
	}
}

// listHeaderRows 返回各标签页正文中列表行之前的标题行数。
func listHeaderRows(tab int, hasError bool) int {
	switch tab {
	case 1:
		return 3
	case 2, 3, 4:
		return 2
	case 5:
		if hasError {
			return 2
		}
		return 1
	}
	return 0
}

func (a *app) mouseBody(x, y int) {
	row := y - a.bodyTop()
	if row < 0 || row >= a.bodyHeight() {
		return
	}
	tab := a.tab
	if tab == 0 || tab == 5 {
		return
	}
	count := a.listCount(tab)
	if count == 0 {
		return
	}
	header := listHeaderRows(tab, a.loadError != "")
	if row < header {
		return
	}
	view := a.listView(tab)
	slot := row - header
	if slot < 0 || slot >= view {
		return
	}
	start := clamp(a.scroll[tab], 0, max(0, count-view))
	idx := start + slot
	if idx < 0 || idx >= count {
		return
	}
	now := time.Now()
	dbl := tab == a.lastClickTab && idx == a.lastClickIdx &&
		now.Sub(a.lastClick) < 450*time.Millisecond
	a.lastClickTab, a.lastClickIdx, a.lastClick = tab, idx, now
	a.sel[tab] = idx
	if dbl {
		a.activateRow(tab, idx)
	}
}

// activateRow 执行与在该行按 Enter 相同的操作。
func (a *app) activateRow(tab, idx int) {
	switch tab {
	case 1:
		if idx < len(a.managers) {
			a.openManagerMenu(a.managers[idx])
		}
	case 2:
		if idx < len(a.devs) {
			a.confirmDev(a.devs[idx])
		}
	case 3:
		if idx < len(a.repos) {
			row := a.repos[idx]
			a.confirmRepos([]string{row.name}, "更新仓库 "+row.name,
				"将克隆或更新仓库 "+row.name+"。\n确定继续？")
		}
	case 4:
		if idx < len(a.releases) {
			row := a.releases[idx]
			a.confirmReleases([]string{row.repo}, "下载 Release · "+row.repo,
				"将下载 "+row.repo+" 匹配 "+row.pattern+" 的文件。\n确定继续？")
		}
	}
}

// boxGeometry 与 centerBox 保持一致，返回居中弹窗的位置与宽度。
func (a *app) boxGeometry(contentLen int) (top, left, width int) {
	width = min(max(30, a.width-8), 68)
	boxLen := contentLen + 2 // 上边框 + 内容 + 下边框
	top = max(0, (a.bodyHeight()-boxLen)/2)
	left = max(0, (a.width-width)/2)
	return
}

func (a *app) mouseMenu(x, y int) {
	items := a.menu.items
	top, left, width := a.boxGeometry(len(items) + 2)
	if x < left || x >= left+width {
		return
	}
	row := y - a.bodyTop() - top - 1
	if row < 0 || row >= len(items) {
		return
	}
	a.menu.sel = row
	item := items[row]
	a.menu = nil
	if item.action != nil {
		item.action()
	}
}

func (a *app) mouseConfirm(x, y int) {
	inner := min(max(30, a.width-8), 60) - 6
	content := wrapText(a.confirm.message, inner)
	top, left, width := a.boxGeometry(len(content) + 2)
	if x < left || x >= left+width {
		return
	}
	row := y - a.bodyTop() - top - 1
	if row != len(content)+1 { // 只有操作按钮行可点击
		return
	}
	if x < left+2+visibleWidth("Enter / y 确认") {
		action := a.confirm.action
		a.confirm = nil
		if action != nil {
			action()
		}
		return
	}
	a.confirm = nil
}

func (a *app) mouseLog(x, y int) {
	// 点击日志底部的提示行返回。
	if y == a.bodyTop()+a.bodyHeight()-1 {
		a.showLog = false
		a.logOffset = 0
	}
}
