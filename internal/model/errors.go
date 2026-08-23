// Package model 定义时序例外路径审查工作台的核心领域实体与错误。
package model

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// 领域错误：所有业务校验失败都返回这些哨兵错误，HTTP 层据此映射状态码。
var (
	ErrNotFound          = errors.New("资源不存在")
	ErrConflict          = errors.New("审查版本冲突：陈旧审查不能覆盖已有结论")
	ErrInvalidState      = errors.New("实体状态不允许该操作")
	ErrUnknownEndpoint   = errors.New("规则引用了未知端点或时钟域")
	ErrCrossSnapshot     = errors.New("规则跨越了不同设计快照")
	ErrClockCycle        = errors.New("时钟域之间存在循环依赖")
	ErrEmptyCoverage     = errors.New("例外规则覆盖空集合，拒绝提交")
	ErrSelfConnect       = errors.New("路径起点与终点相同，拒绝同节点自拼")
	ErrFrozen            = errors.New("设计快照已冻结，不接受修改")
	ErrExpired           = errors.New("设计快照已过期")
	ErrImmutableBundle   = errors.New("约束包已签发，不可修改")
	ErrDuplicateDraft    = errors.New("相同规则文本已存在草稿")
	ErrPathInvalid       = errors.New("路径非法或已失效")
	ErrInvalidInput      = errors.New("输入参数非法")
	ErrInconsistentGraph = errors.New("连接图不一致")
)

// 状态常量：设计快照生命周期。
const (
	SnapshotParsing   = "parsing"    // 解析中：连接图尚未完备
	SnapshotReviewing = "reviewing"  // 可审查：连接图完备，可提交规则
	SnapshotFrozen    = "frozen"     // 已冻结：基线固定，禁止修改
	SnapshotExpired   = "expired"    // 已过期：超过有效期限
)

// 路径/时钟域证明状态。
const (
	PathPending   = "pending"   // 待分析
	PathProven    = "proven"    // 已证明：被规则覆盖
	PathRiskMask  = "risk_mask" // 风险遮蔽：规则意外遮蔽了关键路径
	PathInvalid   = "invalid"   // 无效：端点不存在或图不一致
)

// 例外规则状态。
const (
	RuleDraft    = "draft"    // 草拟
	RulePending  = "pending"  // 待审
	RuleAccepted = "accepted" // 已接受
	RuleRejected = "rejected" // 已驳回
	RuleRevoked  = "revoked"  // 已撤销
)

// 审查决定状态。
const (
	DecisionPending  = "pending"  // 待确认
	DecisionApproved = "approved" // 已批准
	DecisionRework   = "rework"   // 需修改
)

// 约束包状态。
const (
	BundleBuilding    = "building"    // 构建中
	BundleIssued      = "issued"      // 已签发
	BundleSuperseded  = "superseded"  // 已替代
)

// 规则类型。
const (
	RuleTypeFalsePath    = "false_path"   // false_path：完全忽略时序
	RuleTypeMulticycle   = "multicycle"   // multicycle：放宽到 N 周期
	RuleTypeMaxDelay     = "max_delay"    // max_delay：自定义最大延迟约束
)

// 时钟域级别。
const (
	ClockPrimary = "primary" // 主时钟
	ClockDerived = "derived" // 派生时钟（分频/倍频）
)

// 节点类型。
const (
	NodePort = "port"  // 输入输出端口
	NodeReg  = "reg"   // 寄存器（触发器）
	NodeComb = "comb"  // 组合逻辑
)

// Err 包装一条消息为领域错误。
func Err(msg string) error { return errors.New(msg) }

// ErrWrap 包装底层错误并附带操作上下文。
func ErrWrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

// ConflictDetail 携带审查版本冲突的上下文，供接口明确返回冲突。
type ConflictDetail struct {
	RuleID          string    `json:"rule_id"`
	ExpectedVersion int       `json:"expected_version"` // 客户端携带的版本（陈旧）
	CurrentVersion  int       `json:"current_version"`  // 服务端当前版本
	Latest          *Decision `json:"latest,omitempty"` // 已存在的最新决定，陈旧审查不得覆盖
}

// ConflictError 包装 ErrConflict 并携带冲突上下文。
// 审查版本冲突时返回，确保陈旧审查既不覆盖已有结论，又能向接口明确返回冲突。
type ConflictError struct {
	Detail ConflictDetail
}

// Error 实现 error 接口。
func (e *ConflictError) Error() string { return ErrConflict.Error() }

// Unwrap 暴露哨兵错误，使 errors.Is(err, ErrConflict) 成立。
func (e *ConflictError) Unwrap() error { return ErrConflict }

// NewID 生成全局唯一 ID（时间戳 + 加密随机后缀）。
func NewID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// 极低概率失败时退回纳秒时间戳
		return fmt.Sprintf("id-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("id-%d-%s", time.Now().UnixNano(), hex.EncodeToString(b))
}
