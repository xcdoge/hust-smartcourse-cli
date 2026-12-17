package main

import "testing"

func TestParseTaskPointProgress(t *testing.T) {
	html := `<h2 class="xs_head_name fl" tabindex="0"><i class="catalog_points_yi fl"></i> 已完成任务点: <span style="color:#00B368">6</span>/8 <div class="catalog_jindu">`
	done, total, ok := parseTaskPointProgress(html)
	if !ok || done != 6 || total != 8 {
		t.Errorf("解析结果 = %d/%d ok=%v，期望 6/8", done, total, ok)
	}
}

func TestParseTaskPointProgressPlain(t *testing.T) {
	done, total, ok := parseTaskPointProgress("已完成任务点： 88 / 88")
	if !ok || done != 88 || total != 88 {
		t.Errorf("解析结果 = %d/%d ok=%v，期望 88/88", done, total, ok)
	}
}

func TestParseTaskPointProgressMissing(t *testing.T) {
	if _, _, ok := parseTaskPointProgress("暂无章节内容"); ok {
		t.Error("没有该字段时不应解析成功")
	}
}
