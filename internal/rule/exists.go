package rule

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type Exists struct {
	name      string
	exclusive bool
	min       uint16
	max       uint16
	count     uint16
	names     []string
	test      int
	*sync.RWMutex
}

func (rule *Exists) Init() Rule {
	rule.name = "exists"
	rule.exclusive = true
	rule.count = 0
	rule.RWMutex = new(sync.RWMutex)
	rule.test = rand.Intn(100)

	return rule
}

func (rule *Exists) GetName() string {
	rule.RLock()
	defer rule.RUnlock()

	return rule.name
}

// 0 = regex pattern
func (rule *Exists) SetParameters(params []string) error {
	rule.Lock()
	defer rule.Unlock()

	// exists
	if len(params) == 0 {
		rule.min = 1
		rule.max = math.MaxInt16
		return nil
	}

	// exists:
	if params[0] == "" {
		return fmt.Errorf("exists value is empty")
	}

	// exists:1
	split := strings.Split(params[0], "-")
	if len(split) == 1 {
		var value int64
		var err error

		if value, err = strconv.ParseInt(params[0], 10, 16); err != nil {
			return err.(*strconv.NumError).Err
		}

		rule.min = uint16(value)
		rule.max = uint16(value)
		return nil
	}

	// exists:1-4
	var minValue int64
	var maxValue int64
	var err error

	if minValue, err = strconv.ParseInt(split[0], 10, 16); err != nil {
		return err.(*strconv.NumError).Err
	}

	if maxValue, err = strconv.ParseInt(split[1], 10, 16); err != nil {
		return err.(*strconv.NumError).Err
	}

	rule.min = uint16(minValue)
	rule.max = uint16(maxValue)
	return nil
}

func (rule *Exists) GetParameters() []string {
	if rule.getMin() == rule.getMax() {
		return []string{fmt.Sprintf("%d", rule.getMin())}
	}

	return []string{fmt.Sprintf("%d-%d", rule.getMin(), rule.getMax())}
}

func (rule *Exists) GetExclusive() bool {
	rule.RLock()
	defer rule.RUnlock()

	return rule.exclusive
}

func (rule *Exists) Validate(value string, _ string, fail bool) (bool, error) {
	if !fail {
		rule.incrementCount()
		return true, nil
	}

	return rule.getCount() >= rule.getMin() && rule.getCount() <= rule.getMax(), nil
}

func (rule *Exists) getMin() uint16 {
	rule.RLock()
	defer rule.RUnlock()

	return rule.min
}

func (rule *Exists) getMax() uint16 {
	rule.RLock()
	defer rule.RUnlock()

	return rule.max
}

func (rule *Exists) getCount() uint16 {
	rule.RLock()
	defer rule.RUnlock()

	return rule.count
}

func (rule *Exists) incrementCount() {
	rule.Lock()
	defer rule.Unlock()

	rule.count++
}

// AddName remembers a path that was counted by Validate, so an exists
// error can name the files that broke the rule instead of just counting
// them (#258). The linter records the names because it knows the full
// path, while Validate only sees the name without its extension.
func (rule *Exists) AddName(name string) {
	rule.Lock()
	defer rule.Unlock()

	rule.names = append(rule.names, name)
}

func (rule *Exists) getNames() []string {
	rule.RLock()
	defer rule.RUnlock()

	return slices.Clone(rule.names)
}

func (rule *Exists) GetErrorMessage() string {
	var message string
	if rule.getMin() == rule.getMax() {
		message = fmt.Sprintf("%s:%d (found %d", rule.GetName(), rule.getMin(), rule.getCount())
	} else {
		message = fmt.Sprintf("%s:%d-%d (found %d", rule.GetName(), rule.getMin(), rule.getMax(), rule.getCount())
	}

	if names := rule.getNames(); len(names) > 0 {
		slices.Sort(names)
		message += ": " + strings.Join(slices.Compact(names), ", ")
	}

	return message + ")"
}

func (rule *Exists) Copy() Rule {
	rule.RLock()
	defer rule.RUnlock()

	c := new(Exists)
	c.Init()
	c.min = rule.min
	c.max = rule.max

	return c
}
