type DynamicArray struct {
	array  []integer
	length int
	items  int
}

func NewDynamicArray(capacity int) *DynamicArray {
	if capacity <= 0 {
		return nil
	}

	return &DynamicArray{array: make([]integer, capacity)}
}

func (da *DynamicArray) Get(i int) int {
	if !da.isValidIdx(i) {
		return 0
	}

	return da.array[i].value()
}

func (da *DynamicArray) Set(i int, n int) {
	if !da.isValidIdx(i) {
		return
	}
	
	if i >= da.length {
		da.length = i + 1
	}
	
	if !da.array[i].exists() {
		da.items++
	}

	da.array[i] = newInt(n)
}

func (da *DynamicArray) isValidIdx(idx int) bool {
	return idx >= 0 && idx < len(da.array)
}

func (da *DynamicArray) Pushback(n int) {
	// no accounting of the overflow case
	if len(da.array) <= da.length {
		da.resize()
	}

	da.array[da.length] = newInt(n)

	da.length++
	da.items++
}

func (da *DynamicArray) Popback() int {
	if da.length <= 0 {
		return 0
	}

	val := da.array[da.length-1].value()

	da.items--

	// searching for a last existing item in array after removing the current last
	var length int
	for i := da.length-2; i >= 0; i-- {
		if !da.array[i].exists() {
			continue
		}

		length = i+1
		break
	}
	da.length = length
	
	return val
}

func (da *DynamicArray) resize() {
	// no accounting of the overflow case
	newSize := len(da.array)*2
	if newSize == 0 {
		newSize = 1
	}

	newArr := make([]integer, newSize)
	copy(newArr, da.array)

	da.array = newArr
}

func (da *DynamicArray) GetSize() int {
	return da.items
}

func (da *DynamicArray) GetCapacity() int {
	return len(da.array)
}

type integer struct {
	val int
	ok 	bool
}

func newInt(val int) integer {
	return integer{
		val: val,
		ok:  true,
	}
}

func (i integer) get() (int, bool) {
	return i.val, i.ok
}

func (i integer) exists() bool {
	return i.ok
}

func (i integer) value() int {
	return i.val
}
