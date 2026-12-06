/*
start: 7:00pm
idea: map of list of values
t: O(m) s: O(m*n) - m number of vals for a key, n number of keys
end: 7:29pm
*/


type val struct {
	v string
	ts int
}


type TimeMap struct {
	store map[string][]val
}

func Constructor() TimeMap {
	return TimeMap {
		store: make(map[string][]val),
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) { //O(1)
	values, found := this.store[key]
	if !found {
		this.store[key] = []val{{v: value, ts: timestamp}}
		return
	}

	this.store[key] = append(values, val{v: value, ts: timestamp})
}

func (this *TimeMap) Get(key string, timestamp int) string { //O(m)
	values, found := this.store[key]
	if !found {
		return ""
	}

	output := ""
	for i:=0; i<len(values); i++ {
		if values[i].ts <= timestamp {
			output = values[i].v
		} else {
			break
		}
	}

	return output
}
