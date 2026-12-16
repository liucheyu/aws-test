# 開發筆記

預計會實做回音程式，邊實做邊寫教學和說明

## 實做兩種回音程式

1. 基於http rest api
2. 基於websocket呼叫

## 回音程式的呼叫方式

1. 基於http rest api: 使用GET方式呼叫，回應內容於下述的範例
2. 基於websocket呼叫: 搭配一個nodejs程式對go程式做websocket連線，允許從多個終端連線，回應內容於下述的範例


回應範例:
```
{
    "status": "ok",
    "message": null,
    "timestamp": "2026-12-14T08:00:00Z",
    "countPerHour": 5
}
```

## 資料儲存

本地測試: DynamoDB Local

## 教學的撰寫方式:

教學說明依不同案例寫在import下方或func上方或是代碼上方。

- go叫進階的用法，教學寫於[tutorial](./tutorial.md)
- 宣告類這種簡短的參數說明，寫在代碼上方。
- func內容較複雜時，說明寫在func上方。
- 像是牽涉到struct type, receaver等較多元素時，說明寫在import下方
- 牽涉到非程式的部份，像是環境配置、plugin、vscode設定等等，則寫在[tutorial](./tutorial.md)


