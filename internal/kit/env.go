package kit

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// envBool 环境变量布尔解析：1/true/yes/y/on（大小写不敏感）为真，
// 0/false/no/off 为假；未设置按默认 false，无法识别的值打 WARNING 后按
// false 处理（与 EnvBool 一致，仅多接受 y）。
func envBool(name string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	switch v {
	case "1", "true", "yes", "y", "on":
		return true
	case "", "0", "false", "no", "off":
		return false
	}
	fmt.Printf("  WARNING: unrecognized boolean %q for %s, using default\n", v, name)
	return false
}

// envBoolFailClosed 角色/安全开关的布尔解析：非法值按 true 处理并只告警一次
// （拼错 ture 不得静默退回 false 而放开限制/维护写操作）。
func envBoolFailClosed(name string, warn *sync.Once) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	switch v {
	case "1", "true", "yes", "y", "on":
		return true
	case "", "0", "false", "no", "off":
		return false
	}
	warn.Do(func() {
		fmt.Printf("  WARNING: unrecognized boolean %q for %s, treating as true (fail-closed)\n", v, name)
	})
	return true
}

var (
	onlyRouterWarnOnce sync.Once
	backupNodeWarnOnce sync.Once
)

// UnableForce 全冷却兜底开关（环境变量 UNABLE_FORCE，默认 false）。
//
//   - true：全平台统一——某平台凭据全部冷却时，从冷却凭据中选「最早到期」
//     者顶班，保持请求流动；禁用/暂停/session 失效/额度耗尽的凭据绝不参与。
//   - false（默认）：全冷却一律拒绝——冷却凭据绝不参与路由，请求以统一的
//     「no <platform> ... routable: all configured ... are cooling,
//     routing-disabled or bound-exit-blocked」错误失败。
//
// 每次调用实时读环境变量（os.Getenv 开销可忽略），不缓存：容器 env 变更后
// 重启即生效，也无测试隔离问题。
func UnableForce() bool { return envBool("UNABLE_FORCE") }

var disableDirectWarnOnce sync.Once

// DisableDirect 直连禁用开关（环境变量 DISABLE_DIRECT，默认 false）。
//
//   - true：出口解析结果为直连的凭据一律视为不可路由——绑定直连哨兵的凭据
//     在隔离候选过滤阶段即被剔除（pickBoundProxy 返回出口不可用）；未绑定
//     凭据在全局规则为直连（平台代理开关关闭、或代理池空兜底）时同样失效。
//     「当前选择了直连的凭据全部失效」（2026-10-28 用户定）。
//     Loomy 的登录/短信/用户信息等账号服务请求同样经 afree 出口解析，
//     无可用出口时按直连禁用报错（fail-closed）。
//   - false（默认）：与既有行为相同，直连是合法出口。
func DisableDirect() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("DISABLE_DIRECT")))
	switch v {
	case "1", "true", "yes", "y", "on":
		return true
	case "", "0", "false", "no", "off":
		return false
	}
	// 非法值 fail-closed（2026-12-13 P2-d）：安全开关拼错不得 fail-open 放行
	// 直连；警告只打一次（此前每请求一条 WARNING 刷屏）。
	disableDirectWarnOnce.Do(func() {
		fmt.Printf("  WARNING: unrecognized boolean %q for DISABLE_DIRECT, treating as true (fail-closed)\n", v)
	})
	return true
}

// OnlyRouter 仅会话路由开关（环境变量 ONLY_ROUTER，默认 false）。
//
//   - true：所有平台只保留会话路由（chat 请求）与其必要支撑（token 续期、
//     模型目录同步、积分倍率预热等请求路径依赖），签到/保活/余额巡检/补领
//     清扫/额度与 credits 刷新等一切维护任务不启动，源面板的手动触发同样
//     拒绝——面板上的 autoCheckin 等开关被本变量强制覆盖。
//     维护性写操作同样包含在内（2026-12-05 用户定）：凭据→出口绑定只读
//     ——定时重排不启动、出口故障只冷却不改绑/不写排除表、面板绑定写接口
//     409。多实例共享配置时绑定以主实例的同步快照为准。
//   - false（默认）：维护任务按各自配置照常运行。
func OnlyRouter() bool { return envBoolFailClosed("ONLY_ROUTER", &onlyRouterWarnOnce) }

// BackupNode 备用实例开关（环境变量 BACKUP_NODE，默认 false）。
//
//   - false（默认）：本实例是独享实例——「独享平台」列表里的平台正常接入。
//   - true：本实例是备用实例——「独享平台」列表里的平台完全不存在（不列目录、
//     请求 404、面板无页签、后台不签到/不保活/不刷新，零上游调用），用于
//     平台只允许单实例在线、避免多实例互踢。
//
// 实时读取，不缓存；列表本体在 afree-config.json 的 exclusivePlatforms 段。
func BackupNode() bool { return envBoolFailClosed("BACKUP_NODE", &backupNodeWarnOnce) }

func EnvInt(key string) (int, bool) {
	v := EnvStr(key)
	if v == "" {
		return 0, false
	}
	n := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			fmt.Printf("  WARNING: unrecognized integer %q for %s, using default\n", v, key)
			return 0, false
		}
		n = n*10 + int(c-'0')
		// 溢出保护：手写的 n*10+d 没有上界，MAX_BODY_MB=99999999999999999999
		// 会回绕成负数，<< 20 之后得到一个荒谬甚至为负的上限。环境变量是
		// 运维输入，算错了要按"无效"回退默认，而不是悄悄产生一个反向的保护。
		if n > maxEnvInt {
			fmt.Printf("  WARNING: integer %q for %s exceeds %d, using default\n", v, key, maxEnvInt)
			return 0, false
		}
	}
	return n, true
}

// maxEnvInt 环境变量整数的上限（1e9）。所有消费者都是 MB/分钟/次数这类量级，
// 超过它一定是笔误，按无效处理回退默认。
const maxEnvInt = 1_000_000_000

func EnvStr(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func EnvBool(key string) (bool, bool) {
	v := strings.ToLower(EnvStr(key))
	if v == "" {
		return false, false
	}
	switch v {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	}
	fmt.Printf("  WARNING: unrecognized boolean %q for %s, using default\n", v, key)
	return false, false
}
