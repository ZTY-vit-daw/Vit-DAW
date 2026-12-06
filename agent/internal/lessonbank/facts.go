package lessonbank

// 相邻两音走法判定（题库答案复算核的事实层）。
//
// 三个统计口径在本文件定死（验收清单 §4 末行要求写成测试；LESSONBANK-1 卡面：
// 按 S2 行定稿口径实现）：
//
//	口径一（弱起到强拍的跳进算不算相邻）：算。相邻性只按判定序列的先后次序，
//	不按小节/弱起边界切分——依据：S3《东方之珠》点选登记 9 处大跳，其中第 1 处
//	正是弱起音 → 第 1 小节首音的四度跳进（readings pitch-large-leap）。
//	口径二（五声三度 6—1、3—5 算不算级进）：计入级进。判定：3–4 半音对且两音
//	之间被跳过的音级不属于五声音阶（1,2,3,5,6）——即 6—1／3—5 的上下行与跨八度
//	形态（依据：清单 S2 行「五声三度按教材计入级进」）。1—3、2—4、5—7 这类跳过
//	五声音阶内音级的三度仍是小跳。
//	口径三（变化音算不算级进）：参与级进。级位相邻即按半音距离归类，变化音不
//	改变归类——依据：S10《早晨的问候》2̇→♯1̇（含升降号的级位相邻对）计入登记的
//	级进 4 处（板块三统计表）。
//
// 归类基准（半音距离 |Δ|）：0=同音反复；1–2=级进；3–4=三度（小跳，五声三度形态
// 例外计入级进）；≥5=大跳（四度及以上）。
// 方向口径：跳过同音对后的方向事件序列——方向变化=事件序列正负翻转次数
// （板块三统计表 14/5/11 逐格复现）；大跳折回=大跳后第一个方向事件与跳进反向
// （《海港之夜》8 处大跳 7 处折回，占多数 → S11 登记答案 A）。

import (
	"fmt"
	"sort"
)

// PairClass 是相邻两音对的走法归类（口径二生效后 Step 含五声三度）。
type PairClass int

const (
	PairSame PairClass = iota
	PairStep
	PairSmallLeap
	PairLargeLeap
)

func (p PairClass) String() string {
	switch p {
	case PairSame:
		return "same"
	case PairStep:
		return "step"
	case PairSmallLeap:
		return "small_leap"
	case PairLargeLeap:
		return "large_leap"
	}
	return "?"
}

// 五声音阶音级闭集（1,2,3,5,6）。
var pentatonicDegrees = map[int]bool{1: true, 2: true, 3: true, 5: true, 6: true}

// PairInfo 是一对相邻音的完整判定信息。
type PairInfo struct {
	Left, Right     NoteRef
	Semitones       int // Right.Pitch - Left.Pitch
	Class           PairClass
	PentatonicThird bool // 仅 3–4 半音对：五声三度形态（6—1、3—5，含上下行/跨八度）
	Dir             int  // -1 下行 / 0 同音 / +1 上行
}

// diatonicPos 把 (degree, octave) 展平成音级线性位（7 度一行）。
func diatonicPos(degree, octave int) int { return octave*7 + (degree - 1) }

// posToDegree 是 diatonicPos 的音级还原（负八度安全）。
func posToDegree(pos int) int { return ((pos%7)+7)%7 + 1 }

// ClassifyPair 按三口径归类一对相邻音（同音判定只看 MIDI 音高；X 谱
// rhythm_only 材料音高恒 0，全部落同音对——节奏规则不用音高对）。
func ClassifyPair(left, right NoteRef) PairInfo {
	info := PairInfo{Left: left, Right: right}
	if left.Pitch == right.Pitch {
		info.Semitones = 0
		info.Class = PairSame
		return info
	}
	info.Semitones = right.Pitch - left.Pitch
	abs := info.Semitones
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs <= 2:
		info.Class = PairStep // 口径三：变化音参与，按半音距离归类
	case abs <= 4:
		// 三度：口径二判定五声三度形态。
		p1 := diatonicPos(left.Degree, left.Octave)
		p2 := diatonicPos(right.Degree, right.Octave)
		if p2 < p1 {
			p1, p2 = p2, p1
		}
		if p2-p1 == 2 && !pentatonicDegrees[posToDegree(p1+1)] {
			info.Class = PairStep
			info.PentatonicThird = true
		} else {
			info.Class = PairSmallLeap
		}
	default:
		info.Class = PairLargeLeap
	}
	if info.Semitones > 0 {
		info.Dir = 1
	} else if info.Semitones < 0 {
		info.Dir = -1
	}
	return info
}

// PairStats 是一段判定序列的相邻走法统计（口径一/二/三已定死在内）。
type PairStats struct {
	Pairs              int
	Same               int // 同音反复
	StepStrict         int // 严格级进（1–2 半音）
	PentatonicThird    int // 五声三度形态（6—1、3—5；已计入 Step）
	SmallLeap          int // 三度小跳
	LargeLeap          int // 四度及以上大跳
	DirectionChanges   int // 跳过同音对后的方向翻转次数
	LargeLeapWithNext  int // 有紧邻后对的大跳数
	LargeLeapReversals int // 大跳后紧邻对方向反转的次数
	RangeSemitones     int // 音域（最高-最低半音数；不足 2 音时 0）
	AscendingSteps     int // 上行级进对数
	DescendingSteps    int // 下行级进对数
}

// ComputePairStats 对判定序列逐对分类并统计。
func ComputePairStats(notes []NoteRef) ([]PairInfo, PairStats) {
	var stats PairStats
	var pairs []PairInfo
	minP, maxP := 1<<30, -(1 << 30)
	for k := 1; k < len(notes); k++ {
		info := ClassifyPair(notes[k-1], notes[k])
		pairs = append(pairs, info)
		stats.Pairs++
		switch info.Class {
		case PairSame:
			stats.Same++
		case PairStep:
			if info.PentatonicThird {
				stats.PentatonicThird++
			} else {
				stats.StepStrict++
			}
			if info.Dir > 0 {
				stats.AscendingSteps++
			} else if info.Dir < 0 {
				stats.DescendingSteps++
			}
		case PairSmallLeap:
			stats.SmallLeap++
		case PairLargeLeap:
			stats.LargeLeap++
		}
		if notes[k].Pitch < minP {
			minP = notes[k].Pitch
		}
		if notes[k].Pitch > maxP {
			maxP = notes[k].Pitch
		}
	}
	if len(notes) >= 2 {
		stats.RangeSemitones = maxP - minP
	}
	// 口径一自然覆盖弱起跨界对（序列次序即相邻）。
	// 方向变化：跳过同音对，数正负翻转。
	prevDir := 0
	for _, p := range pairs {
		if p.Dir == 0 {
			continue
		}
		if prevDir != 0 && p.Dir != prevDir {
			stats.DirectionChanges++
		}
		prevDir = p.Dir
	}
	// 大跳后折回：取大跳之后第一个方向事件（跳过同音对——同音反复既不是
	// 「顺着原方向继续跳」也不是「折回」）。依据：S11《海港之夜》8 处大跳中
	// 7 处折回（占多数 → 登记答案 A）。
	for k := 0; k < len(pairs); k++ {
		if pairs[k].Class != PairLargeLeap {
			continue
		}
		nextDir := 0
		for j := k + 1; j < len(pairs); j++ {
			if pairs[j].Dir != 0 {
				nextDir = pairs[j].Dir
				break
			}
		}
		if nextDir == 0 {
			continue // 大跳之后没有方向事件可判
		}
		stats.LargeLeapWithNext++
		if nextDir == -pairs[k].Dir {
			stats.LargeLeapReversals++
		}
	}
	return pairs, stats
}

// SameAsPreviousOrdinals 返回「与前一个音一样高」的点选集（1-based 段内序）。
// 跨小节线的同音对按口径一计入（只看序列次序）。
func SameAsPreviousOrdinals(notes []NoteRef) []int {
	var out []int
	for k := 1; k < len(notes); k++ {
		if notes[k].Pitch == notes[k-1].Pitch {
			out = append(out, k+1)
		}
	}
	return out
}

// LargeLeapLandingOrdinals 返回所有大跳的后一个音（1-based 段内序）。
func LargeLeapLandingOrdinals(notes []NoteRef) []int {
	var out []int
	pairs, _ := ComputePairStats(notes)
	for k, p := range pairs {
		if p.Class == PairLargeLeap {
			out = append(out, k+2) // 第 k 对的后音 = 段内第 k+2 个音
		}
	}
	return out
}

// StepLandingOrdinals 返回给定方向级进对的后一个音（1-based 段内序）。
// 521 additive（519 §C G2）：级进口径=口径二（五声三度 6—1、3—5 计入）；
// direction=+1 上行 / -1 下行。寻址惯例与大跳落音、同音反复一致（后音）。
func StepLandingOrdinals(notes []NoteRef, direction int) []int {
	var out []int
	for k := 1; k < len(notes); k++ {
		p := ClassifyPair(notes[k-1], notes[k])
		if p.Class == PairStep && p.Dir == direction {
			out = append(out, k+1)
		}
	}
	return out
}

// ExtremePitches 返回最高/最低音高及各自的段内序集合（不足 2 音报错）。
func ExtremePitches(notes []NoteRef) (maxP, minP int, maxOrd, minOrd []int, err error) {
	if len(notes) < 2 {
		return 0, 0, nil, nil, fmt.Errorf("音高点选须至少 2 个音（got %d）", len(notes))
	}
	maxP, minP = notes[0].Pitch, notes[0].Pitch
	for _, n := range notes[1:] {
		if n.Pitch > maxP {
			maxP = n.Pitch
		}
		if n.Pitch < minP {
			minP = n.Pitch
		}
	}
	for k, n := range notes {
		switch n.Pitch {
		case maxP:
			maxOrd = append(maxOrd, k+1)
		case minP:
			minOrd = append(minOrd, k+1)
		}
	}
	return maxP, minP, maxOrd, minOrd, nil
}

// MostFrequentPitch 返回出现最多的音高与次数（并列最多视为题不适定，ok=false）。
func MostFrequentPitch(notes []NoteRef) (pitch int, count int, ok bool) {
	if len(notes) == 0 {
		return 0, 0, false
	}
	counts := map[int]int{}
	best := 0
	for _, n := range notes {
		counts[n.Pitch]++
		if counts[n.Pitch] > best {
			best = counts[n.Pitch]
		}
	}
	winners := []int{}
	for p, c := range counts {
		if c == best {
			winners = append(winners, p)
		}
	}
	if len(winners) != 1 {
		return 0, best, false
	}
	return winners[0], best, true
}

// PitchIdentity 把音高拆回（degree, octave）形态（点选登记对照用）。
func (e *ReadingEntry) PitchIdentity(pitch int) (degree, octave int, ok bool) {
	if e.KeyNoteMIDI == nil {
		return 0, 0, false
	}
	rel := pitch - *e.KeyNoteMIDI
	oct := 0
	for rel < 0 {
		rel += 12
		oct--
	}
	for rel >= 12 {
		rel -= 12
		oct++
	}
	// rel 现在落在 [0,12)：只有在自然大调级位上才可还原。
	for d := 1; d <= 7; d++ {
		if majorScaleOffsets[d-1] == rel {
			degree, octave = d, oct
			return degree, octave, true
		}
	}
	return 0, 0, false
}

// LongestNoteOrdinal 返回段内最长音的 1-based 序（不唯一视为题不适定）。
func LongestNoteOrdinal(notes []NoteRef) (int, bool) {
	best := 0
	ties := 0
	ordinal := 0
	for k, n := range notes {
		if c := n.Dur.Cmp(notes[best].Dur); k == 0 || c > 0 {
			best = k
			ties = 1
			ordinal = k + 1
		} else if c == 0 {
			ties++
		}
	}
	if ties != 1 {
		return 0, false
	}
	return ordinal, true
}

// DurationsEqual 判断一段音的时值是否全部相等（均分节奏判定）。
func DurationsEqual(notes []NoteRef) bool {
	for _, n := range notes[1:] {
		if n.Dur.Cmp(notes[0].Dur) != 0 {
			return false
		}
	}
	return true
}

// LongShortShape 返回长音位置形态：+1 长在前 / -1 长在后 / 0 均分。
func LongShortShape(notes []NoteRef) int {
	switch c := notes[0].Dur.Cmp(notes[len(notes)-1].Dur); {
	case c > 0:
		return 1
	case c < 0:
		return -1
	default:
		return 0
	}
}

var beatOne = MustBeats("1")

// HasSyncopation 判断切分手法在段内成立：存在 dur>1 的长音从弱拍（非强拍位）
// 开始并越过后面的强拍。strongBeats 是小节内强拍位（0-based 段内偏移）。
func HasSyncopation(notes []NoteRef, windowStart Beats, strongBeats []int) bool {
	for _, n := range notes {
		if n.Dur.Rat.Sign() == 0 {
			continue
		}
		inBar := n.Onset.Sub(windowStart)
		if n.Dur.Rat.Cmp(&beatOne.Rat) <= 0 {
			continue // 只看拖超过一拍的音
		}
		floorBeat := inBar.Floor()
		weak := true
		for _, s := range strongBeats {
			if floorBeat == s {
				weak = false
				break
			}
		}
		if !weak {
			continue
		}
		endBeat := inBar.Add(n.Dur).Floor()
		for _, s := range strongBeats {
			if s > floorBeat && s <= endBeat {
				return true // 越过了后面的强拍
			}
		}
	}
	return false
}

// SortInts 升序排序（点选集合规范化）。
func SortInts(xs []int) []int {
	out := append([]int(nil), xs...)
	sort.Ints(out)
	return out
}
