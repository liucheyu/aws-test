# aws-lambda-pingpong

此專案是藉由使用ping pong api，來測試和學習AWS-Lambda及DynamoDB，詳細事項於下述

1. 設計一個ping pong api部屬到Lambda
2. 定義DynamoDB
3. 設置IAM權限，讓api可讀寫DynamoDB
4. 使用DynamoDB紀錄同一瀏覽器的IP發送過幾次，於pong返回給瀏覽器，並做log
	- 細節1：打進來的IP沒經設定不會是client真實IP
	- 細節2：處理CORS標頭
	- 細節3：主鍵和資料屬性、過期等
	- 細節3：先讀在寫的問題
	- 細節4：DynamoDB Table名稱由Lamba環境變數注入
	- 細節5：連線timeout處理
	
5. 使用CloudWatch Logs查看log
6. 部屬時版本滾動更新
7. 第1～6步用 AWS SAM管理
