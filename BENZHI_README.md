# BENZHI_README

## 项目说明
- 项目：benzhi-project-53bcdb50-78ce-45ea-b2f2-af2f03aab814
- 项目用途：古籍校勘定稿封存服务已完整实现双录差异、专家意见、主校裁决、确定性抽检、缺陷整改复验、只读封存和证据审计闭环。
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 项目描述
- 项目名称：古籍校勘定稿封存服务
- 项目介绍：面向古籍数字化团队的校勘批次治理服务，将同页双录、差异定位、专家意见、主校裁决、确定性抽检与定稿封存串成一条可审计的状态流程，避免未经裁决或质量不足的文本进入定稿库。
- 项目概述：面向古籍数字化团队的校勘批次治理服务，将同页双录、差异定位、专家意见、主校裁决、确定性抽检与定稿封存串成一条可审计的状态流程，避免未经裁决或质量不足的文本进入定稿库。
- 核心工作流：校勘负责人创建批次并登记页序范围，使批次从 DRAFT 进入 TRANSCRIBING；两名录入者分别提交逐页文本及版面定位后，系统在页码、行位和字符片段层面生成差异清单并转为 DISPUTE_REVIEW；校勘专家对每项差异提交意见与依据，主校逐项裁决形成候选定稿并转为 SAMPLE_CHECK；质量人员按服务生成的确定性样本复核，失败时登记缺陷并回到 DISPUTE_REVIEW 完成整改复验，通过后由负责人签署封存，使批次进入 SEALED 且正文、裁决和清单只读。
- 对外接口：仅提供版本化 HTTP JSON API，公开批次建档、双录提交、差异查询、专家意见、主校裁决、抽检与封存端点；所有错误采用统一 JSON 结构。服务监听地址支持 -addr=127.0.0.1:<port>，默认值为 127.0.0.1:19127，并在设置 PORT 为端口号时绑定 127.0.0.1:<PORT>，绝不默认绑定 0.0.0.0 或常见低位端口。

## 标准构建、运行和测试命令
进入容器后执行：
cd '/app' && GOTOOLCHAIN=local go build ./...

cd /app && GOTOOLCHAIN=local go run ./cmd/collation-sealer -self-check -addr=127.0.0.1:19127

cd '/app' && GOTOOLCHAIN=local go test ./...

## Docker 构建和进入容器
chmod +x build_benzhi_docker.sh

./build_benzhi_docker.sh benzhi-project-53bcdb50-78ce-45ea-b2f2-af2f03aab814-amd64 linux/amd64

./build_benzhi_docker.sh benzhi-project-53bcdb50-78ce-45ea-b2f2-af2f03aab814-arm64 linux/arm64

docker run -it benzhi-project-53bcdb50-78ce-45ea-b2f2-af2f03aab814-amd64:latest

## 题目验证命令
1. 预期退出码 0：`go test ./...`
2. 预期退出码 0：`go run ./cmd/collation-sealer -self-check -addr=127.0.0.1:19127`
