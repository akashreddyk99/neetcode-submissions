func hasDuplicate(nums []int) bool {
	mapp:=make(map[int]bool)
	for _,v:=range nums{
		if _,ok:=mapp[v];ok{
			return true
		}
		mapp[v]=true
	}
    return false
}
