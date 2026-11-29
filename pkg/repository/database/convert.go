package database

func convertStringsToAnys(in []string) []any {
	out := make([]any, 0, len(in))
	for _, s := range in {
		out = append(out, s)
	}
	return out
}

// uniqueNonEmptyStrings は空文字と重複を除いた ID のリストを返す。
// IN (...) の要素が 0 件になると SQL を組み立てられないので、BatchGet はこの結果で判定する。
func uniqueNonEmptyStrings(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
