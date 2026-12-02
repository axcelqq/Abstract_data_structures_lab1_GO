package main

import "fmt"

type SNode struct {
	Data string
	Next *SNode
}

type SList struct {
	Head *SNode
	Tail *SNode
	Size int
}

func (l *SList) Push(val string) { // добавление в конец
	n := &SNode{Data: val}
	if l.Head == nil {
		l.Head = n
		l.Tail = n
	} else {
		l.Tail.Next = n
		l.Tail = n
	}
	l.Size++
}

func (l *SList) AddHead(val string) { // добавление в начало
	n := &SNode{Data: val, Next: l.Head}
	l.Head = n
	if l.Tail == nil {
		l.Tail = n
	}
	l.Size++
}

func (l *SList) InsertAfterValue(val, newVal string) { // добавление после значения
	cur := l.Head
	for cur != nil && cur.Data != val {
		cur = cur.Next
	}
	if cur == nil {
		return
	}

	n := &SNode{Data: newVal, Next: cur.Next}
	cur.Next = n
	if cur == l.Tail { // если вставляли после хвоста, обновляем хвост
		l.Tail = n
	}
	l.Size++
}

func (l *SList) InsertBeforeValue(val, newVal string) { // добавление перед значением
	if l.Head == nil {
		return
	}
	if l.Head.Data == val { // если значение в голове, вставляем в начало
		l.AddHead(newVal)
		return
	}

	cur := l.Head
	for cur.Next != nil && cur.Next.Data != val {
		cur = cur.Next
	}
	if cur.Next != nil {
		n := &SNode{Data: newVal, Next: cur.Next}
		cur.Next = n
		l.Size++
	}
}

func (l *SList) RemoveHead() { // удаление из начала
	if l.Head == nil {
		return
	}
	l.Head = l.Head.Next
	if l.Head == nil {
		l.Tail = nil
	}
	l.Size--
}

func (l *SList) RemoveTail() { //  удаление из конца
	if l.Head == nil {
		return
	}
	if l.Head == l.Tail {
		l.Head = nil
		l.Tail = nil
		l.Size--
		return
	}
	cur := l.Head
	for cur.Next != l.Tail {
		cur = cur.Next
	}
	cur.Next = nil
	l.Tail = cur
	l.Size--
}

func (l *SList) RemoveValue(val string) { // удаление первого вхождения
	if l.Head == nil {
		return
	}
	if l.Head.Data == val {
		l.RemoveHead()
		return
	}
	cur := l.Head
	for cur.Next != nil && cur.Next.Data != val {
		cur = cur.Next
	}
	if cur.Next != nil {
		if cur.Next == l.Tail {
			l.Tail = cur
		}
		cur.Next = cur.Next.Next
		l.Size--
	}
}

func (l *SList) RemoveBeforeValue(val string) { // удаление перед значением
	if l.Head == nil {
		return
	}
	var prevPrev, prev *SNode // узел перед удаляемым и сам удаляемый
	cur := l.Head             // узел с искомым значением

	for cur != nil && cur.Data != val {
		prevPrev = prev
		prev = cur
		cur = cur.Next
	}
	if cur == nil || prev == nil {
		return // значение не найдено или стоит в голове — перед ним никого нет
	}

	if prevPrev != nil {
		prevPrev.Next = cur // перекидываем ссылку через удаляемый
	} else {
		l.Head = cur // удаляли голову — обновляем голову
	}
	l.Size--
}

func (l *SList) RemoveAfterValue(val string) { // удаление после значения
	cur := l.Head
	for cur != nil && cur.Data != val { // ищем узел с искомым значением
		cur = cur.Next
	}
	if cur == nil || cur.Next == nil {
		return // не найдено или после него никого нет
	}

	if cur.Next == l.Tail { // удаляли хвост — обновляем хвост
		l.Tail = cur
	}
	cur.Next = cur.Next.Next
	l.Size--
}

func (l *SList) Search(val string) int { // поиск по значению
	cur := l.Head
	idx := 0
	for cur != nil {
		if cur.Data == val {
			return idx
		}
		cur = cur.Next
		idx++
	}
	return -1
}

func (l *SList) Print() {
	cur := l.Head
	for cur != nil {
		fmt.Printf("%s ", cur.Data)
		cur = cur.Next
	}
	fmt.Println()
}
