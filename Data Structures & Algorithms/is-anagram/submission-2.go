func isAnagram(s string, t string) bool {
	arr:=make([]int,26)
	if len(s)!=len(t){
		return false
	}

	for i:=0;i<len(s);i++{
		arr[s[i]-'a']+=1
		arr[t[i]-'a']-=1
	}

	for _,v:=range arr{
		if v!=0{
			return false
		}
	}
	return true

}
