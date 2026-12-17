package main

import "testing"

func TestParseChapterIDsIgnoresFunctionAndDuplicates(t *testing.T) {
	html := `<script>function toOld(courseid, knowledgeid) {};</script>
toOld('1','1001');
toOld('1','1002');
toOld('1','1001');`
	ids := parseChapterIDs(html)
	if len(ids) != 2 || ids[0] != "1001" || ids[1] != "1002" {
		t.Errorf("parseChapterIDs = %v, want [1001 1002]", ids)
	}
	if got := len(parseChapterIDs(`<html>暂无章节内容</html>`)); got != 0 {
		t.Errorf("empty page: %d", got)
	}
}
