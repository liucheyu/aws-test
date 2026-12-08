# aws-lambda-pingpong

此專案是藉由建構ping pong api，部屬到AWS Lambda，藉此來測試和學習AWS Lambda、DynamoDB、IAM、部屬。

## 使用的AWS服務
- AWS Lambda
- DynamoDB
- IAM
- AWS SAM
- CloudWatch

## 技術線
- 程式語言：Python

## 大致的流程
1. 設計一個ping pong api,pong會回應並Log
	- 使用者1小時內的走訪次數
	- 使用者IP
    - 當前時間
    - 當前程式版本	
3. 定義DynamoDB
4. 設置IAM權限，讓api可讀寫DynamoDB
5. 使用DynamoDB紀錄同一瀏覽器的IP發送過幾次，於pong返回給瀏覽器，並做log
	- 細節1：打進來的IP沒經設定不會是client真實IP
	- 細節2：處理CORS標頭
	- 細節3：主鍵和資料屬性、過期等
	- 細節3：先讀在寫的問題
	- 細節4：DynamoDB Table名稱由Lamba環境變數注入
	- 細節5：連線timeout處理
	
6. 使用CloudWatch Logs查看log
7. 部屬時版本滾動更新
8. 第1～6步用 AWS SAM管理
