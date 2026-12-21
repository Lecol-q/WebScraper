package queue

import "errors"

// queue data structure
type Queue struct {
	elements []string
}

// queue functionality includes: Enqueue, Dequeue, peek, isEmpty

// methods for Queue
// q is the receiver, Enqueue is the name. Since Enqueue adds elements we don't need to return anything
func (q *Queue) Enqueue(elem string) {
	q.elements = append(q.elements, elem)
}

func (q *Queue) Dequeue() (string, error) {
	if q.isEmpty() {
		return "", errors.New("Queue is empty. nothing to dequeue")
	}
	element := q.elements[0]
	// edge checking
	if q.getLength() == 1 {
		q.elements = nil
		return element, nil
	}
	// creates a new slice for everything at 1 and after
	q.elements = q.elements[1:]
	return element, nil
}

func (q *Queue) getLength() int {
	return len(q.elements)
}

func (q *Queue) isEmpty() bool {
	return len(q.elements) == 0
}

func (q *Queue) peek() (string, error) {
	if q.isEmpty() {
		return "", errors.New("Empty Queue")
	}
	return q.elements[0], nil
}
