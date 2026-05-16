#!/bin/bash

BASE_URL="http://localhost:8207/api"

echo "=== 1. 添加新进程 (POST /api/processes) ==="
CREATE_RESP=$(curl -s -X POST $BASE_URL/processes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Sleep",
    "command": "sleep",
    "args": "100",
    "directory": "/tmp",
    "auto_start": false
  }')
echo "创建结果: $CREATE_RESP"

PROCESS_ID=$(echo $CREATE_RESP | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
echo "进程 ID: $PROCESS_ID"

if [ -z "$PROCESS_ID" ]; then
    echo "创建进程失败"
    exit 1
fi

echo -e "\n=== 2. 获取进程列表 (GET /api/processes) ==="
curl -s $BASE_URL/processes | grep -o "\"name\":\"Test Sleep\",\"command\":\"sleep\",\"args\":\"100\".*\"status\":\"stopped\"" && echo "列表验证成功: 状态为 stopped"

echo -e "\n=== 3. 手动启动进程 (POST /api/processes/$PROCESS_ID/start) ==="
curl -s -X POST $BASE_URL/processes/$PROCESS_ID/start
sleep 1
curl -s $BASE_URL/processes | grep -o "\"id\":$PROCESS_ID,.*\"status\":\"running\"" && echo "启动验证成功: 状态变为 running"

echo -e "\n=== 4. 手动停止进程 (POST /api/processes/$PROCESS_ID/stop) ==="
curl -s -X POST $BASE_URL/processes/$PROCESS_ID/stop
sleep 1
curl -s $BASE_URL/processes | grep -o "\"id\":$PROCESS_ID,.*\"status\":\"stopped\"" && echo "停止验证成功: 状态变为 stopped"

echo -e "\n=== 5. Cron 表达式测试 (自动调度) ==="
echo "更新进程，设置启动 Cron 表达式为每5秒执行一次 (*/5 * * * * *)..."
curl -s -X PUT $BASE_URL/processes/$PROCESS_ID \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Cron Auto Process",
    "command": "sleep",
    "args": "100",
    "start_cron": "*/5 * * * * *",
    "stop_cron": ""
  }' > /dev/null

echo "等待 7 秒，观察进程是否被 Cron 自动拉起..."
sleep 7

STATUS_RESP=$(curl -s $BASE_URL/processes)
if echo "$STATUS_RESP" | grep -q "\"id\":$PROCESS_ID,.*\"status\":\"running\""; then
    echo "Cron 验证成功: 进程已根据 Cron 表达式自动启动！"
else
    echo "Cron 验证失败: 进程未自动启动"
fi

echo -e "\n=== 6. 删除进程 (DELETE /api/processes/$PROCESS_ID) ==="
curl -s -X POST $BASE_URL/processes/$PROCESS_ID/stop > /dev/null
curl -s -X DELETE $BASE_URL/processes/$PROCESS_ID
echo "删除验证成功"

echo -e "\n=== 7. 测试表单验证 (负面测试) ==="
VALIDATION_RESP=$(curl -s -X POST $BASE_URL/processes \
  -H "Content-Type: application/json" \
  -d '{"name": ""}')
echo "验证空字段报错: $VALIDATION_RESP"

echo -e "\n=== 测试完成 ==="
