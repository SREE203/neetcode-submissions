func simplifyPath(path string) string {
	ls := strings.Split(path, "/")
	sl := make([]string, 0)
	for _, a := range ls {
		if a == ".." && len(sl) > 0{
			sl = sl[:len(sl)-1]
		}else if a == ".."{
			continue
		}else if a == "" || a == "."{
			continue
		}else{
			sl = append(sl, a)
		}
	}
	res := "/" + strings.Join(sl, "/")
	return res
}
