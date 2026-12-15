// Provenance: holiday filters ported from azuyalabs/yasumi 2.13.0
// (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.
// Upstream files: src/Yasumi/Filters/*.php.

package holidays

import (
	"iter"
	"slices"
	"time"
)

// HolidayList is a chronologically ordered collection of holidays returned by
// filters. It supports counting unique holidays (counting a substitute holiday
// together with its original holiday only once, matching PHP's AbstractFilter),
// further filtering, and Go range iteration.
//
// PHP equivalent: Yasumi\Filters\AbstractFilter subclasses.
type HolidayList struct {
	items []*Holiday
}

// NewHolidayList wraps a slice of holidays into a [HolidayList].
func NewHolidayList(items []*Holiday) *HolidayList {
	cp := make([]*Holiday, 0, len(items))
	for _, h := range items {
		if h != nil {
			cp = append(cp, h)
		}
	}
	return &HolidayList{items: cp}
}

// Holidays returns a copy of the filtered holidays slice.
func (l *HolidayList) Holidays() []*Holiday {
	if l == nil {
		return nil
	}
	return slices.Clone(l.items)
}

// Len returns the total number of entries in the list, including separate
// substitute holiday entries. Compare with [HolidayList.Count], which counts
// substituted holidays once like PHP's AbstractFilter::count.
func (l *HolidayList) Len() int {
	if l == nil {
		return 0
	}
	return len(l.items)
}

// Count returns the number of unique holidays in the list. When both a holiday
// and its substitute appear in the list, they are counted once.
//
// PHP equivalent: AbstractFilter::count.
func (l *HolidayList) Count() int {
	if l == nil {
		return 0
	}
	return countUniqueHolidays(l.items)
}

// HolidayNames returns the holiday keys in list order.
func (l *HolidayList) HolidayNames() []string {
	if l == nil {
		return nil
	}
	names := make([]string, len(l.items))
	for i, h := range l.items {
		names[i] = h.Key()
	}
	return names
}

// HolidayDates returns a map of holiday key to "YYYY-MM-DD" date string.
func (l *HolidayList) HolidayDates() map[string]string {
	if l == nil {
		return nil
	}
	dates := make(map[string]string, len(l.items))
	for _, h := range l.items {
		dates[h.Key()] = h.String()
	}
	return dates
}

// All returns an iterator over (key, holiday) pairs in list order.
func (l *HolidayList) All() iter.Seq2[string, *Holiday] {
	return func(yield func(string, *Holiday) bool) {
		if l == nil {
			return
		}
		for _, h := range l.items {
			if !yield(h.Key(), h) {
				return
			}
		}
	}
}

// ByType filters the list to holidays of the given [Type].
func (l *HolidayList) ByType(t Type) *HolidayList {
	if l == nil {
		return &HolidayList{}
	}
	out := make([]*Holiday, 0, len(l.items))
	for _, h := range l.items {
		if h.Type() == t {
			out = append(out, h)
		}
	}
	return &HolidayList{items: out}
}

// Official returns holidays of [TypeOfficial].
//
// PHP equivalent: Yasumi\Filters\OfficialHolidaysFilter.
func (l *HolidayList) Official() *HolidayList { return l.ByType(TypeOfficial) }

// Bank returns holidays of [TypeBank].
//
// PHP equivalent: Yasumi\Filters\BankHolidaysFilter.
func (l *HolidayList) Bank() *HolidayList { return l.ByType(TypeBank) }

// Observed returns holidays of [TypeObservance].
//
// PHP equivalent: Yasumi\Filters\ObservedHolidaysFilter.
func (l *HolidayList) Observed() *HolidayList { return l.ByType(TypeObservance) }

// Seasonal returns holidays of [TypeSeason].
//
// PHP equivalent: Yasumi\Filters\SeasonalHolidaysFilter.
func (l *HolidayList) Seasonal() *HolidayList { return l.ByType(TypeSeason) }

// Other returns holidays of [TypeOther].
//
// PHP equivalent: Yasumi\Filters\OtherHolidaysFilter.
func (l *HolidayList) Other() *HolidayList { return l.ByType(TypeOther) }

// Between returns holidays whose date falls between startDate and endDate.
// By default boundaries are inclusive (equals = true). Pass false to exclude
// the start and end dates.
//
// PHP equivalent: Yasumi\Filters\BetweenFilter.
func (l *HolidayList) Between(startDate, endDate time.Time, equals ...bool) *HolidayList {
	if l == nil {
		return &HolidayList{}
	}
	inclusive := true
	if len(equals) > 0 {
		inclusive = equals[0]
	}
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	out := make([]*Holiday, 0, len(l.items))
	for _, h := range l.items {
		d := h.String()
		if inclusive {
			if d >= startStr && d <= endStr {
				out = append(out, h)
			}
		} else {
			if d > startStr && d < endStr {
				out = append(out, h)
			}
		}
	}
	return &HolidayList{items: out}
}

// On returns holidays occurring on the calendar date of date.
//
// PHP equivalent: Yasumi\Filters\OnFilter.
func (l *HolidayList) On(date time.Time) *HolidayList {
	if l == nil {
		return &HolidayList{}
	}
	target := date.Format("2006-01-02")
	out := make([]*Holiday, 0, len(l.items))
	for _, h := range l.items {
		if h.String() == target {
			out = append(out, h)
		}
	}
	return &HolidayList{items: out}
}

// OfficialHolidaysFilter filters holidays to [TypeOfficial].
//
// PHP equivalent: new Yasumi\Filters\OfficialHolidaysFilter($iterator).
func OfficialHolidaysFilter(items []*Holiday) *HolidayList {
	return NewHolidayList(items).Official()
}

// BankHolidaysFilter filters holidays to [TypeBank].
//
// PHP equivalent: new Yasumi\Filters\BankHolidaysFilter($iterator).
func BankHolidaysFilter(items []*Holiday) *HolidayList {
	return NewHolidayList(items).Bank()
}

// ObservedHolidaysFilter filters holidays to [TypeObservance].
//
// PHP equivalent: new Yasumi\Filters\ObservedHolidaysFilter($iterator).
func ObservedHolidaysFilter(items []*Holiday) *HolidayList {
	return NewHolidayList(items).Observed()
}

// SeasonalHolidaysFilter filters holidays to [TypeSeason].
//
// PHP equivalent: new Yasumi\Filters\SeasonalHolidaysFilter($iterator).
func SeasonalHolidaysFilter(items []*Holiday) *HolidayList {
	return NewHolidayList(items).Seasonal()
}

// OtherHolidaysFilter filters holidays to [TypeOther].
//
// PHP equivalent: new Yasumi\Filters\OtherHolidaysFilter($iterator).
func OtherHolidaysFilter(items []*Holiday) *HolidayList {
	return NewHolidayList(items).Other()
}

// BetweenFilter filters holidays between startDate and endDate.
// Boundaries are inclusive by default; pass equals = false to exclude them.
//
// PHP equivalent: new Yasumi\Filters\BetweenFilter($iterator, $startDate, $endDate, $equal).
func BetweenFilter(items []*Holiday, startDate, endDate time.Time, equals ...bool) *HolidayList {
	return NewHolidayList(items).Between(startDate, endDate, equals...)
}

// OnFilter filters holidays occurring on date.
//
// PHP equivalent: new Yasumi\Filters\OnFilter($iterator, $date).
func OnFilter(items []*Holiday, date time.Time) *HolidayList {
	return NewHolidayList(items).On(date)
}

func countUniqueHolidays(items []*Holiday) int {
	seen := make(map[string]struct{}, len(items))
	for _, h := range items {
		if h == nil {
			continue
		}
		if sub := h.SubstitutedHoliday(); sub != nil {
			seen[sub.Key()] = struct{}{}
		} else {
			seen[h.Key()] = struct{}{}
		}
	}
	return len(seen)
}
