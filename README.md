# algorithmExerciseProject-GO

个人 Go 语言语法和算法练习，收录 24 道力扣（LeetCode）题解。

![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go&logoColor=white)

## 使用方式

题解都在 `题目` 目录，文件名是「题号. 题目名」。把文件里的函数复制到力扣即可提交，其中 232 和 703 题为避免重名，构造函数带了题号后缀，提交时需改回 `Constructor`；仓库没有测试用例。

`题目` 目录名是中文，Go 不支持把它作为包路径导入，`go build ./...` 会报错。需要检查编译时，进入目录按文件执行：

```bash
cd 题目 && go vet *.go
```

根目录的 `main.go` 是临时调试用的草稿，`list_node.go` 和 `tree_node.go` 是链表、二叉树的结构定义。

## 题解索引

| 题号 | 题目 | 难度 | 题解 |
| --- | --- | --- | --- |
| 1 | [两数之和](https://leetcode.cn/problems/two-sum/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/1.%20%E4%B8%A4%E6%95%B0%E4%B9%8B%E5%92%8C.go) |
| 20 | [有效的括号](https://leetcode.cn/problems/valid-parentheses/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/20.%20%E6%9C%89%E6%95%88%E7%9A%84%E6%8B%AC%E5%8F%B7.go) |
| 21 | [合并两个有序链表](https://leetcode.cn/problems/merge-two-sorted-lists/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/21.%20%E5%90%88%E5%B9%B6%E4%B8%A4%E4%B8%AA%E6%9C%89%E5%BA%8F%E9%93%BE%E8%A1%A8.go) |
| 50 | [Pow(x, n)](https://leetcode.cn/problems/powx-n/) | 中等 | [代码](%E9%A2%98%E7%9B%AE/50.%20Pow%28x%2C%20n%29.go) |
| 58 | [最后一个单词的长度](https://leetcode.cn/problems/length-of-last-word/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/58.%E6%9C%80%E5%90%8E%E4%B8%80%E4%B8%AA%E5%8D%95%E8%AF%8D%E7%9A%84%E9%95%BF%E5%BA%A6.go) |
| 88 | [合并两个有序数组](https://leetcode.cn/problems/merge-sorted-array/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/88.%20%E5%90%88%E5%B9%B6%E4%B8%A4%E4%B8%AA%E6%9C%89%E5%BA%8F%E6%95%B0%E7%BB%84.go) |
| 89 | [格雷编码](https://leetcode.cn/problems/gray-code/) | 中等 | [代码](%E9%A2%98%E7%9B%AE/89.%20%E6%A0%BC%E9%9B%B7%E7%BC%96%E7%A0%81.go) |
| 121 | [买卖股票的最佳时机](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/121.%20%E4%B9%B0%E5%8D%96%E8%82%A1%E7%A5%A8%E7%9A%84%E6%9C%80%E4%BD%B3%E6%97%B6%E6%9C%BA.go) |
| 142 | [环形链表 II](https://leetcode.cn/problems/linked-list-cycle-ii/) | 中等 | [代码](%E9%A2%98%E7%9B%AE/142.%20%E7%8E%AF%E5%BD%A2%E9%93%BE%E8%A1%A8%20II.go) |
| 205 | [同构字符串](https://leetcode.cn/problems/isomorphic-strings/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/205.%20%E5%90%8C%E6%9E%84%E5%AD%97%E7%AC%A6%E4%B8%B2.go) |
| 206 | [反转链表](https://leetcode.cn/problems/reverse-linked-list/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/206.%20%E5%8F%8D%E8%BD%AC%E9%93%BE%E8%A1%A8.go) |
| 232 | [用栈实现队列](https://leetcode.cn/problems/implement-queue-using-stacks/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/232.%20%E7%94%A8%E6%A0%88%E5%AE%9E%E7%8E%B0%E9%98%9F%E5%88%97.go) |
| 292 | [Nim 游戏](https://leetcode.cn/problems/nim-game/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/292.%20Nim%20%E6%B8%B8%E6%88%8F.go) |
| 392 | [判断子序列](https://leetcode.cn/problems/is-subsequence/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/392.%20%E5%88%A4%E6%96%AD%E5%AD%90%E5%BA%8F%E5%88%97.go) |
| 409 | [最长回文串](https://leetcode.cn/problems/longest-palindrome/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/409.%20%E6%9C%80%E9%95%BF%E5%9B%9E%E6%96%87%E4%B8%B2.go) |
| 589 | [N 叉树的前序遍历](https://leetcode.cn/problems/n-ary-tree-preorder-traversal/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/589.%20N%20%E5%8F%89%E6%A0%91%E7%9A%84%E5%89%8D%E5%BA%8F%E9%81%8D%E5%8E%86.go) |
| 590 | [N 叉树的后序遍历](https://leetcode.cn/problems/n-ary-tree-postorder-traversal/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/590.%20N%20%E5%8F%89%E6%A0%91%E7%9A%84%E5%90%8E%E5%BA%8F%E9%81%8D%E5%8E%86.go) |
| 703 | [数据流中的第 K 大元素](https://leetcode.cn/problems/kth-largest-element-in-a-stream/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/703.%20%E6%95%B0%E6%8D%AE%E6%B5%81%E4%B8%AD%E7%9A%84%E7%AC%AC%20K%20%E5%A4%A7%E5%85%83%E7%B4%A0.go) |
| 724 | [寻找数组的中心下标](https://leetcode.cn/problems/find-pivot-index/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/724.%20%E5%AF%BB%E6%89%BE%E6%95%B0%E7%BB%84%E7%9A%84%E4%B8%AD%E5%BF%83%E4%B8%8B%E6%A0%87.go) |
| 766 | [托普利茨矩阵](https://leetcode.cn/problems/toeplitz-matrix/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/766.%20%E6%89%98%E6%99%AE%E5%88%A9%E8%8C%A8%E7%9F%A9%E9%98%B5.go) |
| 767 | [重构字符串](https://leetcode.cn/problems/reorganize-string/) | 中等 | [代码](%E9%A2%98%E7%9B%AE/767.%20%E9%87%8D%E6%9E%84%E5%AD%97%E7%AC%A6%E4%B8%B2.go) |
| 876 | [链表的中间结点](https://leetcode.cn/problems/middle-of-the-linked-list/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/876.%20%E9%93%BE%E8%A1%A8%E7%9A%84%E4%B8%AD%E9%97%B4%E7%BB%93%E7%82%B9.go) |
| 1480 | [一维数组的动态和](https://leetcode.cn/problems/running-sum-of-1d-array/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/1480.%20%E4%B8%80%E7%BB%B4%E6%95%B0%E7%BB%84%E7%9A%84%E5%8A%A8%E6%80%81%E5%92%8C.go) |
| 2549 | [统计桌面上的不同数字](https://leetcode.cn/problems/count-distinct-numbers-on-board/) | 简单 | [代码](%E9%A2%98%E7%9B%AE/2549.%20%E7%BB%9F%E8%AE%A1%E6%A1%8C%E9%9D%A2%E4%B8%8A%E7%9A%84%E4%B8%8D%E5%90%8C%E6%95%B0%E5%AD%97.go) |

## 说明

题目来自[力扣](https://leetcode.cn)，权利归原权利人所有。
