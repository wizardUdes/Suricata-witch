package ml

import (
	"fmt"
	"math"
	"math/rand"
)

// IsolationForest 孤立森林算法实现
type IsolationForest struct {
	trees     []IsolationTree
	threshold float64
	trained   bool
}

// IsolationTree 孤立树
type IsolationTree struct {
	root *IsolationNode
}

// IsolationNode 孤立树节点
type IsolationNode struct {
	feature   int
	threshold float64
	left      *IsolationNode
	right     *IsolationNode
	isLeaf    bool
	depth     int
}

// NewIsolationForest 创建孤立森林
func NewIsolationForest(threshold float64) *IsolationForest {
	return &IsolationForest{
		threshold: threshold,
		trees:     make([]IsolationTree, 0),
	}
}

// Train 训练孤立森林
func (f *IsolationForest) Train(data [][]float64) error {
	if len(data) == 0 {
		return fmt.Errorf("训练数据为空")
	}

	numTrees := 100 // 树的数量
	sampleSize := int(math.Min(256, float64(len(data)))) // 采样大小

	f.trees = make([]IsolationTree, numTrees)

	for i := 0; i < numTrees; i++ {
		// 随机采样
		sample := f.randomSample(data, sampleSize)
		
		// 构建树
		f.trees[i] = IsolationTree{
			root: f.buildTree(sample, 0, int(math.Ceil(math.Log2(float64(sampleSize))))),
		}
	}

	f.trained = true
	return nil
}

// Predict 预测异常分数
func (f *IsolationForest) Predict(data []float64) (float64, error) {
	if !f.trained {
		return 0, fmt.Errorf("模型未训练")
	}

	var totalScore float64
	for _, tree := range f.trees {
		pathLength := f.pathLength(tree.root, data, 0)
		totalScore += pathLength
	}

	avgPathLength := totalScore / float64(len(f.trees))
	
	// 计算异常分数 (0-1)
	c := f.averagePathLength(256) // 期望路径长度
	score := math.Pow(2, -avgPathLength/c)
	
	return score, nil
}

// IsAnomaly 判断是否为异常
func (f *IsolationForest) IsAnomaly(score float64) bool {
	return score > f.threshold
}

// GetThreshold 获取阈值
func (f *IsolationForest) GetThreshold() float64 {
	return f.threshold
}

// SetThreshold 设置阈值
func (f *IsolationForest) SetThreshold(threshold float64) {
	f.threshold = threshold
}

// randomSample 随机采样
func (f *IsolationForest) randomSample(data [][]float64, size int) [][]float64 {
	if size >= len(data) {
		return data
	}

	sample := make([][]float64, size)
	for i := 0; i < size; i++ {
		idx := rand.Intn(len(data))
		sample[i] = data[idx]
	}
	return sample
}

// buildTree 构建孤立树
func (f *IsolationForest) buildTree(data [][]float64, depth, maxDepth int) *IsolationNode {
	if len(data) <= 1 || depth >= maxDepth {
		return &IsolationNode{
			isLeaf: true,
			depth:  depth,
		}
	}

	// 随机选择特征
	feature := rand.Intn(len(data[0]))
	
	// 获取特征值范围
	min, max := f.getFeatureRange(data, feature)
	if min == max {
		return &IsolationNode{
			isLeaf: true,
			depth:  depth,
		}
	}

	// 随机选择分割点
	threshold := min + rand.Float64()*(max-min)

	// 分割数据
	left, right := f.splitData(data, feature, threshold)

	return &IsolationNode{
		feature:   feature,
		threshold: threshold,
		left:      f.buildTree(left, depth+1, maxDepth),
		right:     f.buildTree(right, depth+1, maxDepth),
		isLeaf:    false,
		depth:     depth,
	}
}

// getFeatureRange 获取特征值范围
func (f *IsolationForest) getFeatureRange(data [][]float64, feature int) (float64, float64) {
	if len(data) == 0 {
		return 0, 0
	}

	min, max := data[0][feature], data[0][feature]
	for _, row := range data {
		if row[feature] < min {
			min = row[feature]
		}
		if row[feature] > max {
			max = row[feature]
		}
	}
	return min, max
}

// splitData 分割数据
func (f *IsolationForest) splitData(data [][]float64, feature int, threshold float64) ([][]float64, [][]float64) {
	left := make([][]float64, 0)
	right := make([][]float64, 0)

	for _, row := range data {
		if row[feature] < threshold {
			left = append(left, row)
		} else {
			right = append(right, row)
		}
	}

	return left, right
}

// pathLength 计算路径长度
func (f *IsolationForest) pathLength(node *IsolationNode, data []float64, depth int) float64 {
	if node.isLeaf {
		return float64(depth)
	}

	if data[node.feature] < node.threshold {
		return f.pathLength(node.left, data, depth+1)
	} else {
		return f.pathLength(node.right, data, depth+1)
	}
}

// averagePathLength 计算期望路径长度
func (f *IsolationForest) averagePathLength(n int) float64 {
	if n <= 1 {
		return 0
	}
	return 2.0*(math.Log(float64(n-1))+0.5772156649) - (2.0*float64(n-1))/float64(n)
}

// OneClassSVM 单类支持向量机（简化实现）
type OneClassSVM struct {
	threshold float64
	trained   bool
	support   [][]float64
	weights   []float64
}

// NewOneClassSVM 创建单类SVM
func NewOneClassSVM(threshold float64) *OneClassSVM {
	return &OneClassSVM{
		threshold: threshold,
	}
}

// Train 训练单类SVM
func (s *OneClassSVM) Train(data [][]float64) error {
	if len(data) == 0 {
		return fmt.Errorf("训练数据为空")
	}

	// 简化实现：使用k-means聚类的中心点作为支持向量
	s.support = s.findCentroids(data, 10) // 10个聚类中心
	s.weights = make([]float64, len(s.support))
	
	for i := range s.weights {
		s.weights[i] = 1.0
	}

	s.trained = true
	return nil
}

// Predict 预测异常分数
func (s *OneClassSVM) Predict(data []float64) (float64, error) {
	if !s.trained {
		return 0, fmt.Errorf("模型未训练")
	}

	// 计算到支持向量的最小距离
	minDistance := math.Inf(1)
	
	for _, support := range s.support {
		distance := s.euclideanDistance(data, support)
		if distance < minDistance {
			minDistance = distance
		}
	}

	// 归一化距离作为异常分数
	score := math.Min(1.0, minDistance/10.0)
	return score, nil
}

// IsAnomaly 判断是否为异常
func (s *OneClassSVM) IsAnomaly(score float64) bool {
	return score > s.threshold
}

// GetThreshold 获取阈值
func (s *OneClassSVM) GetThreshold() float64 {
	return s.threshold
}

// SetThreshold 设置阈值
func (s *OneClassSVM) SetThreshold(threshold float64) {
	s.threshold = threshold
}

// findCentroids 查找聚类中心
func (s *OneClassSVM) findCentroids(data [][]float64, k int) [][]float64 {
	if len(data) <= k {
		return data
	}

	// 简化的k-means实现
	centroids := make([][]float64, k)
	
	// 随机初始化中心点
	for i := 0; i < k; i++ {
		idx := rand.Intn(len(data))
		centroids[i] = make([]float64, len(data[idx]))
		copy(centroids[i], data[idx])
	}

	// 迭代优化
	for iter := 0; iter < 10; iter++ {
		clusters := make([][][]float64, k)
		
		// 分配点到最近的中心
		for _, point := range data {
			minDist := math.Inf(1)
			minIdx := 0
			
			for i, centroid := range centroids {
				dist := s.euclideanDistance(point, centroid)
				if dist < minDist {
					minDist = dist
					minIdx = i
				}
			}
			
			clusters[minIdx] = append(clusters[minIdx], point)
		}
		
		// 更新中心点
		for i, cluster := range clusters {
			if len(cluster) > 0 {
				centroids[i] = s.calculateMean(cluster)
			}
		}
	}

	return centroids
}

// euclideanDistance 计算欧几里得距离
func (s *OneClassSVM) euclideanDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.Inf(1)
	}

	var sum float64
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	
	return math.Sqrt(sum)
}

// calculateMean 计算均值
func (s *OneClassSVM) calculateMean(points [][]float64) []float64 {
	if len(points) == 0 {
		return nil
	}

	mean := make([]float64, len(points[0]))
	for _, point := range points {
		for i, val := range point {
			mean[i] += val
		}
	}

	for i := range mean {
		mean[i] /= float64(len(points))
	}

	return mean
}

// LocalOutlierFactor 局部离群因子
type LocalOutlierFactor struct {
	threshold float64
	trained   bool
	data      [][]float64
	k         int
}

// NewLocalOutlierFactor 创建LOF
func NewLocalOutlierFactor(threshold float64) *LocalOutlierFactor {
	return &LocalOutlierFactor{
		threshold: threshold,
		k:         10, // 邻居数量
	}
}

// Train 训练LOF
func (l *LocalOutlierFactor) Train(data [][]float64) error {
	if len(data) == 0 {
		return fmt.Errorf("训练数据为空")
	}

	l.data = make([][]float64, len(data))
	for i, row := range data {
		l.data[i] = make([]float64, len(row))
		copy(l.data[i], row)
	}

	l.trained = true
	return nil
}

// Predict 预测异常分数
func (l *LocalOutlierFactor) Predict(data []float64) (float64, error) {
	if !l.trained {
		return 0, fmt.Errorf("模型未训练")
	}

	// 计算LOF分数
	lof := l.calculateLOF(data)
	
	// 归一化分数
	score := math.Min(1.0, (lof-1.0)/4.0) // 假设正常值LOF≈1
	if score < 0 {
		score = 0
	}
	
	return score, nil
}

// IsAnomaly 判断是否为异常
func (l *LocalOutlierFactor) IsAnomaly(score float64) bool {
	return score > l.threshold
}

// GetThreshold 获取阈值
func (l *LocalOutlierFactor) GetThreshold() float64 {
	return l.threshold
}

// SetThreshold 设置阈值
func (l *LocalOutlierFactor) SetThreshold(threshold float64) {
	l.threshold = threshold
}

// calculateLOF 计算LOF分数
func (l *LocalOutlierFactor) calculateLOF(point []float64) float64 {
	// 简化的LOF实现
	distances := make([]float64, len(l.data))
	
	for i, dataPoint := range l.data {
		distances[i] = l.euclideanDistance(point, dataPoint)
	}

	// 找到k个最近邻
	kNeighbors := l.findKNeighbors(distances, l.k)
	
	if len(kNeighbors) == 0 {
		return 1.0
	}

	// 计算局部可达密度
	lrd := l.calculateLRD(point, kNeighbors)
	
	// 计算邻居的平均LRD
	var sumNeighborLRD float64
	for _, neighborIdx := range kNeighbors {
		neighborLRD := l.calculateLRD(l.data[neighborIdx], l.findKNeighbors(l.calculateDistances(l.data[neighborIdx]), l.k))
		sumNeighborLRD += neighborLRD
	}
	
	avgNeighborLRD := sumNeighborLRD / float64(len(kNeighbors))
	
	// LOF = 邻居平均LRD / 点的LRD
	if lrd == 0 {
		return 5.0 // 高异常分数
	}
	
	return avgNeighborLRD / lrd
}

// findKNeighbors 找到k个最近邻
func (l *LocalOutlierFactor) findKNeighbors(distances []float64, k int) []int {
	type indexDistance struct {
		index    int
		distance float64
	}

	pairs := make([]indexDistance, len(distances))
	for i, dist := range distances {
		pairs[i] = indexDistance{i, dist}
	}

	// 排序并取前k个
	for i := 0; i < len(pairs)-1; i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[i].distance > pairs[j].distance {
				pairs[i], pairs[j] = pairs[j], pairs[i]
			}
		}
	}

	if k > len(pairs) {
		k = len(pairs)
	}

	neighbors := make([]int, k)
	for i := 0; i < k; i++ {
		neighbors[i] = pairs[i].index
	}

	return neighbors
}

// calculateLRD 计算局部可达密度
func (l *LocalOutlierFactor) calculateLRD(point []float64, neighbors []int) float64 {
	if len(neighbors) == 0 {
		return 0
	}

	var sumReachDist float64
	for _, neighborIdx := range neighbors {
		reachDist := l.reachabilityDistance(point, l.data[neighborIdx], neighbors)
		sumReachDist += reachDist
	}

	avgReachDist := sumReachDist / float64(len(neighbors))
	if avgReachDist == 0 {
		return math.Inf(1)
	}

	return 1.0 / avgReachDist
}

// reachabilityDistance 计算可达距离
func (l *LocalOutlierFactor) reachabilityDistance(point, neighbor []float64, neighborIndices []int) float64 {
	actualDist := l.euclideanDistance(point, neighbor)
	
	// k-distance of neighbor
	neighborDistances := l.calculateDistances(neighbor)
	kNeighbors := l.findKNeighbors(neighborDistances, l.k)
	
	if len(kNeighbors) == 0 {
		return actualDist
	}
	
	kDist := neighborDistances[kNeighbors[len(kNeighbors)-1]]
	
	return math.Max(actualDist, kDist)
}

// calculateDistances 计算到所有点的距离
func (l *LocalOutlierFactor) calculateDistances(point []float64) []float64 {
	distances := make([]float64, len(l.data))
	for i, dataPoint := range l.data {
		distances[i] = l.euclideanDistance(point, dataPoint)
	}
	return distances
}

// euclideanDistance 计算欧几里得距离
func (l *LocalOutlierFactor) euclideanDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.Inf(1)
	}

	var sum float64
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	
	return math.Sqrt(sum)
}