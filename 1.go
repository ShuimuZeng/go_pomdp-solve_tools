package main

import (
	"fmt"
	"os"
	"path/filepath"
	// "sort"
	"strconv"
	"strings"
	"syscall"
)
// ProcessInfo 用来存放单个进程的关键信息
type ProcessInfo struct {
	PID     int
	Name    string
	State   string
	RSS     string // 实际占用的物理内存 (VmRSS)
	Cmdline string
}

func FindLinuxPIDs(processName string) ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	var pids []int
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue // 跳过非数字目录
		}

		// 读取 /proc/<pid>/comm 获取进程名（长度上限通常为 15 字符）
		commPath := filepath.Join("/proc", entry.Name(), "comm")
		data, err := os.ReadFile(commPath)
		if err != nil {
			continue // 进程可能刚刚退出，忽略即可
		}

		if strings.TrimSpace(string(data)) == processName {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

func KillLinuxProcess(pid int, force bool) error{
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("查找进程 %d 失败: %w", pid, err)
	}
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}

	if err := proc.Signal(sig); err != nil {
		return fmt.Errorf("向进程 %d 发送信号失败: %w", pid, err)
	}
	return nil
}

func policy_convertor(
	initB []float64,
	pg map[int]PolicyNode,
	alphas []AlphaVector,
	observations []int, // 模拟每一步收到的观测值 obs（比如 []int{0, 1, 0}）
) {
	// 1. 通过 belief 和 alpha 表找到起始节点
	currentNode, initVal := findBestNode(initB, alphas)
	fmt.Printf("初始最优节点: %d (期望价值 V(b): %.4f)\n", currentNode, initVal)

	// 2. 开始 rollout 循环
	for step, obs := range observations {
		node, exists := pg[currentNode]
		if !exists {
			fmt.Printf("Step %d: 节点 %d 在 pg 中不存在，提前终止\n", step, currentNode)
			break
		}

		// 打印当前步执行的动作
		fmt.Printf("Step %d | 当前节点: %d -> 执行动作: %d | 收到观测: %d\n",
			step, currentNode, node.Action, obs)

		// 检查观测值下标是否越界
		if obs < 0 || obs >= len(node.Next) {
			fmt.Printf("Step %d: 无效的观测值 %d，提前终止\n", step, obs)
			break
		}

		// 查表转移到下一个节点
		nextNode := node.Next[obs]
		if nextNode == -1 {
			fmt.Printf("Step %d: 遇到终止节点 (-1)，rollout 结束\n", step)
			break
		}

		currentNode = nextNode
	}
}

func main() {
	pids,err :=FindLinuxPIDs("pomdp-solve")
	if err !=nil{
		fmt.Println("An error has occured: ", err)
	}
	fmt.Println("We find process ids: ", pids)
    pid := pids[0]
    if err_kill := KillLinuxProcess(pid,true);err_kill!=nil{
		fmt.Println("The process is not successfully killed.")
		return
   }
   fmt.Println("Hello, World!")
}