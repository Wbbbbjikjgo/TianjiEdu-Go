package handler

import (
	"testing"
)

// TestSendSms 测试短信发送（需要阿里云SMS API Key，当前不执行）
func TestSendSms(t *testing.T) {
	t.Skip("跳过：阿里云SMS API Key未申请，不执行测试")

	// 以下为实际测试代码（需要API Key时取消Skip）
	// accessKeyId := os.Getenv("ALIYUN_SMS_ACCESS_KEY_ID")
	// accessKeySecret := os.Getenv("ALIYUN_SMS_ACCESS_KEY_SECRET")
	// client, _ := dysmsapi20170525.NewClient(&openapi.Config{
	//     AccessKeyId:     &accessKeyId,
	//     AccessKeySecret: &accessKeySecret,
	//     Endpoint:        strPtr("dysmsapi.aliyuncs.com"),
	// })
	// request := &dysmsapi20170525.SendSmsRequest{
	//     PhoneNumbers:  strPtr("13800138000"),
	//     SignName:      strPtr("天机学堂"),
	//     TemplateCode:  strPtr("SMS_123456"),
	//     TemplateParam: strPtr(`{"name":"测试课程"}`),
	// }
	// resp, err := client.SendSms(request)
	// if err != nil {
	//     t.Fatalf("短信发送失败: %v", err)
	// }
	// t.Logf("发送结果: %s", *resp.Body.Code)
}

// TestSendSmsBatch 测试批量短信发送（不执行）
func TestSendSmsBatch(t *testing.T) {
	t.Skip("跳过：阿里云SMS API Key未申请，不执行测试")
}
