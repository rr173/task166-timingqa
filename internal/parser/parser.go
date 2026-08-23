// Package parser 解析设计快照的连接图描述文本，产出时钟域、节点与边。
package parser

import (
	"fmt"
	"strconv"
	"strings"

	"task166-timingqa/internal/model"
)

// Design 是解析产物：一套节点/边/时钟域，准备落入快照。
type Design struct {
	Clocks []model.ClockDomain
	Nodes  []model.GraphNode
	Edges  []model.Edge
}

// Parse 解析设计描述文本。
// 支持的行语法：
//
//	clock <name> <freqMHz> [phase] [derived:<parent>]
//	port  <name> [critical]
//	reg   <name> <clock> [critical]
//	comb  <name> [critical]
//	edge  <from> <to> <delayPS>
//	# 注释
func Parse(text string) (*Design, error) {
	d := &Design{}
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil, fmt.Errorf("line %d: 语法错误 %q", i+1, line)
		}
		kind := fields[0]
		name := fields[1]
		switch kind {
		case "clock":
			if len(fields) < 3 {
				return nil, fmt.Errorf("line %d: clock 需要频率", i+1)
			}
			freq, err := strconv.ParseFloat(fields[2], 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: 频率非法 %q", i+1, fields[2])
			}
			cd := model.ClockDomain{
				ID:        model.NewID(),
				Name:      name,
				Frequency: freq,
				Kind:      model.ClockPrimary,
			}
			phaseSet := false
			for _, f := range fields[3:] {
				if strings.HasPrefix(f, "derived:") {
					cd.Kind = model.ClockDerived
					cd.ParentID = strings.TrimPrefix(f, "derived:")
					continue
				}
				if !phaseSet {
					if phase, err := strconv.ParseFloat(f, 64); err == nil {
						cd.Phase = phase
						phaseSet = true
					}
				}
			}
			d.Clocks = append(d.Clocks, cd)
		case "port", "reg", "comb":
			n := model.GraphNode{
				ID:   model.NewID(),
				Name: name,
				Kind: kind,
			}
			if kind == "reg" {
				if len(fields) < 3 {
					return nil, fmt.Errorf("line %d: reg 需要时钟", i+1)
				}
				n.ClockID = fields[2]
			}
			if len(fields) > 3 {
				for _, f := range fields[3:] {
					if f == "critical" {
						n.Critical = true
					}
				}
			}
			if n.Critical {
				n.Metadata = "critical"
			}
			d.Nodes = append(d.Nodes, n)
		case "edge":
			if len(fields) < 4 {
				return nil, fmt.Errorf("line %d: edge 需要 from to delay", i+1)
			}
			delay, err := strconv.ParseInt(fields[3], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: 延迟非法 %q", i+1, fields[3])
			}
			d.Edges = append(d.Edges, model.Edge{
				ID:      model.NewID(),
				FromID:  fields[1],
				ToID:    fields[2],
				DelayPS: delay,
			})
		default:
			return nil, fmt.Errorf("line %d: 未知指令 %q", i+1, kind)
		}
	}
	d.resolveClockRefs()
	if err := d.Validate(); err != nil {
		return nil, err
	}
	return d, nil
}

// resolveClockRefs 把节点 ClockID 字段中的时钟名称解析为时钟域 ID。
func (d *Design) resolveClockRefs() {
	nameToID := make(map[string]string, len(d.Clocks))
	for _, c := range d.Clocks {
		nameToID[c.Name] = c.ID
	}
	for i := range d.Nodes {
		if id, ok := nameToID[d.Nodes[i].ClockID]; ok {
			d.Nodes[i].ClockID = id
		}
	}
}

// Validate 检查设计自洽性：时钟唯一、引用存在。
func (d *Design) Validate() error {
	clockNames := map[string]bool{}
	clockIDs := map[string]bool{}
	for _, c := range d.Clocks {
		if clockNames[c.Name] {
			return fmt.Errorf("时钟域重复: %s", c.Name)
		}
		clockNames[c.Name] = true
		clockIDs[c.ID] = true
	}
	nodeNames := map[string]bool{}
	for _, n := range d.Nodes {
		if nodeNames[n.Name] {
			return fmt.Errorf("节点重复: %s", n.Name)
		}
		nodeNames[n.Name] = true
		if n.Kind == model.NodeReg && n.ClockID != "" && !clockNames[n.ClockID] && !clockIDs[n.ClockID] {
			return fmt.Errorf("寄存器 %s 引用未知时钟 %s", n.Name, n.ClockID)
		}
	}
	for _, e := range d.Edges {
		if !nodeNames[e.FromID] {
			return fmt.Errorf("边起点未知: %s", e.FromID)
		}
		if !nodeNames[e.ToID] {
			return fmt.Errorf("边终点未知: %s", e.ToID)
		}
		if e.FromID == e.ToID {
			return fmt.Errorf("边自环: %s", e.FromID)
		}
	}
	// 校验派生时钟父时钟存在
	for _, c := range d.Clocks {
		if c.Kind == model.ClockDerived && !clockNames[c.ParentID] {
			return fmt.Errorf("派生时钟 %s 父时钟未知: %s", c.Name, c.ParentID)
		}
	}
	return nil
}
