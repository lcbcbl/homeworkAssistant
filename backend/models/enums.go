package models

// 作业类型枚举
type AssignmentType string

const (
	AssignmentTypeHomework AssignmentType = "homework" // 作业
	AssignmentTypeExam     AssignmentType = "exam"     // 考试
	AssignmentTypeQuiz     AssignmentType = "quiz"     // 测验
)

// 成绩类型枚举
type ScoreType string

const (
	ScoreTypePercentage ScoreType = "percentage" // 百分制
	ScoreTypeGrade      ScoreType = "grade"      // 等级制
)

// 作业状态枚举
type AssignmentStatus string

const (
	AssignmentStatusGrading   AssignmentStatus = "grading"   // 批改中
	AssignmentStatusCompleted AssignmentStatus = "completed" // 已完成
)

// 成绩等级枚举（传统等级，自定义等级在GradeConfig中存储）
type Grade string

const (
	GradeA Grade = "A"
	GradeB Grade = "B"
	GradeC Grade = "C"
	GradeD Grade = "D"
	GradeE Grade = "E"
)
