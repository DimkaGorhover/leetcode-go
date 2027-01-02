package lc0981

// TimeMap stores multiple values for the same key at different timestamps.
type TimeMap struct {
	table map[string]*valueStruct
}

// Constructor creates an empty TimeMap.
func Constructor() TimeMap {
	return TimeMap{
		table: make(map[string]*valueStruct),
	}
}

// Set stores the value for the key at the given timestamp.
// Timestamps of all calls are strictly increasing.
func (m *TimeMap) Set(key string, value string, timestamp int) {
	v := m.table[key]
	if v == nil {
		v = newValueStruct()
		m.table[key] = v
	}
	v.set(value, timestamp)
}

// Get returns the value set for the key at the largest timestamp not exceeding
// the given one, or "" if there is none.
func (m *TimeMap) Get(key string, timestamp int) string {
	v := m.table[key]
	if v == nil {
		return ""
	}
	return v.get(timestamp)
}

type valueStruct struct {
	list         []pair
	table        map[int]string
	minTimestamp int
	maxTimestamp int
}

func newValueStruct() *valueStruct {
	return &valueStruct{
		table:        make(map[int]string),
		minTimestamp: 100_00_001,
		maxTimestamp: -10_000_001,
	}
}

func (v *valueStruct) set(value string, timestamp int) {
	v.list = append(v.list, pair{
		value:     value,
		timestamp: timestamp,
	})
	v.table[timestamp] = value
	v.minTimestamp = min(v.minTimestamp, timestamp)
	v.maxTimestamp = max(v.maxTimestamp, timestamp)
}

func (v *valueStruct) get(timestamp int) string {
	if len(v.list) == 0 || timestamp < v.minTimestamp {
		return ""
	}
	if timestamp > v.maxTimestamp {
		return v.list[len(v.list)-1].value
	}

	cached, found := v.table[timestamp]
	if found {
		return cached
	}

	low := 0
	high := len(v.list) - 1

	for low <= high {
		mid := (low + high) >> 1
		midVal := v.list[mid]
		midTimestamp := midVal.timestamp
		switch {
		case midTimestamp < timestamp:
			low = mid + 1
		case midTimestamp > timestamp:
			high = mid - 1
		default:
			return midVal.value
		}
	}

	low--
	if low < 0 {
		return ""
	}

	return v.list[low].value
}

type pair struct {
	value     string
	timestamp int
}
