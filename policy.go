package main

import(
	"fmt"
	"os"
	"strconv"
	"strings"
	"math"
)

type LineCounter interface{
	CountLines() int //this interface needs further consideration
}

type AlphaVector struct {
	Action int       // 动作编号，如 0, 1, 2
	Values []float64 // 对应的 alpha 向量，如 [-81.59..., 28.40...]
}

type PolicyNode struct {
	Action int   // 第2列：当前节点要执行的动作
	Next   []int // 后面的列：不同观测值对应的下一个节点（"-" 存成 -1）
}

func ReadPg(filename string) string{
	data, err := os.ReadFile(filename)
	if err!=nil{
		fmt.Println("The read is not sucessful.")
		return ""
	}
	// fmt.Println(string(data))
	return string(data)
}

func ReadAlp(filename string) string{
	data, err := os.ReadFile(filename)
	if err!=nil{
		fmt.Println("The read is not successful.")
		return ""
	}
	// fmt.Println(string(data))
	// fmt.Println(strings.Count(string(data),"\n")+1)
	return string(data)
}

func Belief_convert(initial_b string) []float64 {
	trimmed := strings.TrimSpace(initial_b)
	if trimmed == "" {
		return []float64{}
	}

	// 如果命令行传进来带方括号，比如 "[0.2, 0.8]"，顺手去掉头尾的 [ 和 ]
	trimmed = strings.Trim(trimmed, "[]")

	parts := strings.Split(trimmed, ",")
	result := make([]float64, len(parts))
	for i, p := range parts {
		num, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return []float64{}
		}
		result[i] = num
	}

	return result
}

func pg_convertor(pg string) int{
	// 1. 去掉首尾多余的换行/空格，然后按行分割
	lines := strings.Split(strings.TrimSpace(pg), "\n")
	rows := len(lines)
	// 2. 用 strings.Fields 按空格拆分第一行，自动处理单空格/多空格/Tab
	cols := 0
	if rows > 0 {
		fields := strings.Fields(lines[0])
		cols = len(fields)
	}

	fmt.Printf("行数: %d, 总列数: %d\n", rows, cols)
	// 如果你想排除前两列（比如只要后面的观测/转移列数）：
	fmt.Printf("后面的列数: %d\n", cols-2)
	return 0
}

func ReadAlphaTable(content string) ([]AlphaVector, error) {
	var table []AlphaVector

	// 1. 按行分割（先统一把 Windows 的 \r\n 换成 \n，避免空行判断出错）
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	// 2. 过滤掉所有空行，只保留有内容的行
	var nonEmptyLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			nonEmptyLines = append(nonEmptyLines, trimmed)
		}
	}

	// 3. 每次步长为 2（i 是动作行，i+1 是向量行）
	for i := 0; i+1 < len(nonEmptyLines); i += 2 {
		// 解析动作编号
		action, err := strconv.Atoi(nonEmptyLines[i])
		if err != nil {
			return nil, fmt.Errorf("解析动作失败 (%s): %v", nonEmptyLines[i], err)
		}

		// 解析 float64 向量
		valFields := strings.Fields(nonEmptyLines[i+1])
		values := make([]float64, 0, len(valFields))
		for _, s := range valFields {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return nil, fmt.Errorf("解析浮点数失败 (%s): %v", s, err)
			}
			values = append(values, v)
		}

		table = append(table, AlphaVector{
			Action: action,
			Values: values,
		})
	}

	return table, nil
}

func Pg_Table_convertor(content string) [][]string{
	lines := strings.Split(strings.TrimSpace(content), "\n")
	
	// 初始化二维切片，先分配好“行数”
	table := make([][]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue // 跳过空行
		}
		// 每一行按空格拆成一维切片，直接放进 table
		fields := strings.Fields(line)
		table = append(table, fields)
	}
	return table
}

func ReadPg_convert(pgFile string) map[int]PolicyNode {
	// 读取文件（如果你之前已经写了读取逻辑，保留你的即可）
	data, err := os.ReadFile(pgFile)
	if err != nil {
		fmt.Println("读取 .pg 文件失败:", err)
		return nil
	}

	pg := make(map[int]PolicyNode)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		nodeID, _ := strconv.Atoi(fields[0])
		action, _ := strconv.Atoi(fields[1])

		var nextNodes []int
		for _, s := range fields[2:] {
			if s == "-" {
				nextNodes = append(nextNodes, -1)
			} else {
				id, _ := strconv.Atoi(s)
				nextNodes = append(nextNodes, id)
			}
		}
		pg[nodeID] = PolicyNode{Action: action, Next: nextNodes}
	}
	return pg
}

func alp_convertor(alp string) int{
	line_count := strings.Count(string(alp),"\n")+1
	return line_count
}

//here we do the dot product 
func dotProduct(b, alpha []float64) float64 {
	sum := 0.0
	for i := range b {
		sum += b[i] * alpha[i]
	}
	return sum
}

// find the id of the best beginning node
func findBestNode(b []float64, alphas []AlphaVector) (bestNodeID int, bestValue float64) {
	bestValue = math.Inf(-1) // 初始化为负无穷
	bestNodeID = 0

	for i, a := range alphas {
		val := dotProduct(b, a.Values)
		if val > bestValue {
			bestValue = val
			bestNodeID = i
		}
	}
	return bestNodeID, bestValue
}

// 替换你原来的 policy_convertor
func policy_convertor(
	initB []float64,
	pg map[int]PolicyNode,
	alphas []AlphaVector,
	obsIndex int, // 每次固定走的观测下标，比如 0；如果想随机走，下面可以改成 rand.Intn
) {
	// 1. 找到起始最优节点
	currentNode, initVal := findBestNode(initB, alphas)
	fmt.Printf("初始最优节点: %d (期望价值 V(b): %.4f)\n", currentNode, initVal)

	// 2. 用 map 记录每个节点第一次出现时的步数，用来检测环
	visited := make(map[int]int)
	var path []int

	for step := 0; ; step++ {
		node, exists := pg[currentNode]
		if !exists {
			fmt.Printf("Step %d: 节点 %d 在 pg 中不存在，终止\n", step, currentNode)
			break
		}

		// 检查是否成环
		if startStep, seen := visited[currentNode]; seen {
			fmt.Printf("\n>>> 检测到成环！在第 %d 步回到了节点 %d（首次出现在第 %d 步）\n", step, currentNode, startStep)
			fmt.Printf(">>> 完整路径: %v -> %d\n", path, currentNode)
			fmt.Printf(">>> 环（Cycle）部分: %v -> %d\n", path[startStep:], currentNode)
			break
		}

		// 记录当前节点
		visited[currentNode] = step
		path = append(path, currentNode)

		fmt.Printf("Step %d | 节点: %d -> 执行动作: %d | 可选转移: %v\n",
			step, currentNode, node.Action, node.Next)

		// 如果没有可用观测转移，直接结束
		if len(node.Next) == 0 || obsIndex < 0 || obsIndex >= len(node.Next) {
			fmt.Printf("Step %d: 无效的观测下标 %d，终止\n", step, obsIndex)
			break
		}

		nextNode := node.Next[obsIndex]
		if nextNode == -1 {
			fmt.Printf("Step %d: 遇到终止节点 (-1)，结束\n", step)
			break
		}

		currentNode = nextNode
	}
}

// rolloutAllPolicies: 从起始节点出发，用 DFS 把所有可能的分支（直到成环或终止）都展开打印出来
func rolloutAllPolicies(startNode int, pg map[int]PolicyNode) {
	visited := make(map[int]int) // 记录当前路径上：节点ID -> 首次出现的步数
	var path []string            // 记录路径上的每一步描述

	var dfs func(curr int, step int)
	dfs = func(curr int, step int) {
		node, exists := pg[curr]
		if !exists {
			fmt.Printf("  [终止] 节点 %d 不存在 | 路径: %s\n", curr, strings.Join(path, " -> "))
			return
		}

		// 如果当前节点已经在当前路径里出现过，说明找到一个环！
		if startStep, seen := visited[curr]; seen {
			fmt.Printf("  [成环] 回到节点 %d (第 %d 步处成环)\n", curr, startStep)
			fmt.Printf("         完整轨迹: %s -> (回到 N%d)\n", strings.Join(path, " -> "), curr)
			fmt.Printf("         循环策略: %s -> (回到 N%d)\n\n", strings.Join(path[startStep:], " -> "), curr)
			return
		}

		// 记录当前节点进入当前路径
		visited[curr] = step
		defer delete(visited, curr) // 回溯时移除，不影响其他分支的探索

		// 如果没有后继转移（叶子节点）
		if len(node.Next) == 0 {
			path = append(path, fmt.Sprintf("N%d(A%d)", curr, node.Action))
			fmt.Printf("  [结束] 无后续转移 | 路径: %s\n\n", strings.Join(path, " -> "))
			path = path[:len(path)-1]
			return
		}

		// 遍历所有可能的观测值 obs（0, 1, ...）
		for obs, nextNode := range node.Next {
			stepDesc := fmt.Sprintf("N%d(A%d)--[O%d]-->", curr, node.Action, obs)
			path = append(path, stepDesc)

			if nextNode == -1 {
				fmt.Printf("  [终止] 遇到 -1 | 路径: %s END\n\n", strings.Join(path, " -> "))
			} else {
				dfs(nextNode, step+1)
			}

			// 回溯：弹出刚才加入的那一步
			path = path[:len(path)-1]
		}
	}

	fmt.Printf("=== 从最优起始节点 %d 开始展开所有离线策略 ===\n\n", startNode)
	dfs(startNode, 0)
}

func main(){
	fmt.Println("This file will take an beleive state, a .pg file and, an .alpha file and simulate out the policy.")
	pg_file := os.Args[1]
	ReadPg(pg_file)
	alpha_file := os.Args[2]
	ReadAlp(alpha_file)
	fmt.Println(alp_convertor(ReadAlp(alpha_file)))
	fmt.Println(pg_convertor(ReadPg(pg_file)))
	// fmt.Println(ReadPg_convert(pg_file))
	map_pg := ReadPg_convert(pg_file)
	Pg_table := Pg_Table_convertor(ReadPg(pg_file))
	alp_table,err := ReadAlphaTable(ReadAlp(alpha_file))
	fmt.Println(alp_table,err)
	fmt.Println(Pg_table)
	init_b := os.Args[3]
	fmt.Println("We ara having a initial belief state: ", init_b)
	converted_b :=Belief_convert(init_b)
	fmt.Println(converted_b)

	best_node, bestValue:=findBestNode(converted_b,alp_table)
	fmt.Println("We find the best node and value for b is: ", best_node,bestValue)
	rolloutAllPolicies(best_node,map_pg)
	// fmt.Println("These are the policies starting from b", policies)
}
