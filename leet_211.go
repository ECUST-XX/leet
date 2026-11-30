package main

type WordDictionary struct {
	m   map[byte]*WordDictionary
	end bool
}

func Constructor211() WordDictionary {
	return WordDictionary{
		m: make(map[byte]*WordDictionary),
	}
}

func (this *WordDictionary) AddWord(word string) {
	w := this
	for i := 0; i < len(word); i++ {
		if w.m[word[i]] == nil {
			w.m[word[i]] = &WordDictionary{
				m: make(map[byte]*WordDictionary),
			}
		}
		w = w.m[word[i]]
	}
	w.end = true
}

func (this *WordDictionary) Search(word string) bool {
	return this.SearchDot(word, 0)
}

func (this *WordDictionary) SearchDot(word string, i int) bool {
	if i == len(word) {
		return this.end
	}

	w := this
	if len(w.m) == 0 {
		return false
	}

	if word[i] == '.' {
		for _, v := range w.m {
			if v.SearchDot(word, i+1) {
				return true
			}
		}
	} else {
		if w.m[word[i]] != nil {
			return w.m[word[i]].SearchDot(word, i+1)
		}
	}

	return false
}

/**
 * Your WordDictionary object will be instantiated and called as such:
 * obj := Constructor();
 * obj.AddWord(word);
 * param_2 := obj.Search(word);
 */
