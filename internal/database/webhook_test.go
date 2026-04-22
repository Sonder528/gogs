package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/core"

	"gogs.io/gogs/internal/conf"
	"gogs.io/gogs/internal/errx"
)

func TestNormalizeWebhookURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic URL",
			input:    "https://example.com/webhook",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with trailing slash",
			input:    "https://example.com/webhook/",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with uppercase scheme",
			input:    "HTTPS://example.com/webhook",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with uppercase host",
			input:    "https://EXAMPLE.COM/webhook",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with uppercase scheme and host",
			input:    "HTTPS://EXAMPLE.COM/webhook/",
			expected: "https://example.com/webhook",
		},
		{
			name:     "URL with query string",
			input:    "https://example.com/webhook?token=abc123",
			expected: "https://example.com/webhook?token=abc123",
		},
		{
			name:     "URL with query string and trailing slash",
			input:    "https://example.com/webhook/?token=abc123",
			expected: "https://example.com/webhook?token=abc123",
		},
		{
			name:     "URL with fragment",
			input:    "https://example.com/webhook#section",
			expected: "https://example.com/webhook#section",
		},
		{
			name:     "root path",
			input:    "https://example.com/",
			expected: "https://example.com/",
		},
		{
			name:     "empty path",
			input:    "https://example.com",
			expected: "https://example.com",
		},
		{
			name:     "multiple trailing slashes",
			input:    "https://example.com/webhook//",
			expected: "https://example.com/webhook/",
		},
		{
			name:     "invalid URL (should return as-is)",
			input:    "not-a-url",
			expected: "not-a-url",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := normalizeWebhookURL(test.input)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestErrWebhookURLAlreadyExist(t *testing.T) {
	err := ErrWebhookURLAlreadyExist{
		args: errx.Args{
			"url": "https://example.com/webhook",
		},
	}

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.Equal(t, "https://example.com/webhook", err.URL())
	assert.Contains(t, err.Error(), "https://example.com/webhook")
}

func TestErrWebhookURLAlreadyExist_URLNotFound(t *testing.T) {
	err := ErrWebhookURLAlreadyExist{
		args: errx.Args{},
	}

	assert.Equal(t, "<url not found>", err.URL())
}

func TestIsErrWebhookURLAlreadyExist(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "ErrWebhookURLAlreadyExist",
			err: ErrWebhookURLAlreadyExist{
				args: errx.Args{"url": "https://example.com/webhook"},
			},
			expected: true,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "other error",
			err:      assert.AnError,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := IsErrWebhookURLAlreadyExist(test.err)
			assert.Equal(t, test.expected, result)
		})
	}
}

func setupTestDB(t *testing.T) {
	dbPath := filepath.Join(os.TempDir(), "gogs-webhook-test.db")
	_ = os.Remove(dbPath)

	conf.Database = conf.DatabaseOpts{
		Type: "sqlite3",
		Path: dbPath,
	}

	var err error
	x, err = getEngine()
	require.NoError(t, err)

	x.SetMapper(core.GonicMapper{})
	err = x.StoreEngine("InnoDB").Sync2(legacyTables...)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = os.Remove(dbPath)
	})
}

func TestCreateWebhook_DuplicateURL(t *testing.T) {
	setupTestDB(t)

	webhook1 := &Webhook{
		RepoID:       1,
		URL:          "https://example.com/webhook",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err := webhook1.UpdateEvent()
	require.NoError(t, err)

	t.Log("=== 测试1：新增第一个地址 ===")
	t.Logf("URL: %s", webhook1.URL)
	err = CreateWebhook(webhook1)
	require.NoError(t, err)
	t.Logf("结果：成功创建，ID=%d", webhook1.ID)
	assert.Greater(t, webhook1.ID, int64(0))

	t.Log("\n=== 测试2：新增完全相同的地址（应该被拦截）===")
	webhook2 := &Webhook{
		RepoID:       1,
		URL:          "https://example.com/webhook",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err = webhook2.UpdateEvent()
	require.NoError(t, err)

	t.Logf("URL: %s", webhook2.URL)
	err = CreateWebhook(webhook2)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	var duplicateErr ErrWebhookURLAlreadyExist
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "https://example.com/webhook", duplicateErr.URL())

	t.Log("\n=== 测试3：新增只有大小写不同的地址（应该被拦截）===")
	webhook3 := &Webhook{
		RepoID:       1,
		URL:          "HTTPS://EXAMPLE.COM/webhook",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err = webhook3.UpdateEvent()
	require.NoError(t, err)

	t.Logf("URL: %s", webhook3.URL)
	err = CreateWebhook(webhook3)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "HTTPS://EXAMPLE.COM/webhook", duplicateErr.URL())

	t.Log("\n=== 测试4：新增只有末尾斜杠不同的地址（应该被拦截）===")
	webhook4 := &Webhook{
		RepoID:       1,
		URL:          "https://example.com/webhook/",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err = webhook4.UpdateEvent()
	require.NoError(t, err)

	t.Logf("URL: %s", webhook4.URL)
	err = CreateWebhook(webhook4)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "https://example.com/webhook/", duplicateErr.URL())

	t.Log("\n=== 测试5：新增大小写和末尾斜杠都不同的地址（应该被拦截）===")
	webhook5 := &Webhook{
		RepoID:       1,
		URL:          "HTTPS://EXAMPLE.COM/webhook/",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err = webhook5.UpdateEvent()
	require.NoError(t, err)

	t.Logf("URL: %s", webhook5.URL)
	err = CreateWebhook(webhook5)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "HTTPS://EXAMPLE.COM/webhook/", duplicateErr.URL())

	t.Log("\n=== 测试6：新增不同类型的 webhook（应该允许）===")
	webhook6 := &Webhook{
		RepoID:       1,
		URL:          "https://example.com/webhook",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: SLACK,
	}
	err = webhook6.UpdateEvent()
	require.NoError(t, err)

	t.Logf("URL: %s, 类型: SLACK", webhook6.URL)
	err = CreateWebhook(webhook6)
	require.NoError(t, err)
	t.Logf("结果：成功创建，ID=%d", webhook6.ID)
	assert.Greater(t, webhook6.ID, int64(0))

	t.Log("\n=== 新增拦截测试全部完成 ===")
}

func TestUpdateWebhook_DuplicateURL(t *testing.T) {
	setupTestDB(t)

	t.Log("=== 准备测试数据 ===")

	webhook1 := &Webhook{
		RepoID:       1,
		URL:          "https://example.com/webhook1",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err := webhook1.UpdateEvent()
	require.NoError(t, err)
	err = CreateWebhook(webhook1)
	require.NoError(t, err)
	t.Logf("创建 webhook1: URL=%s, ID=%d", webhook1.URL, webhook1.ID)

	webhook2 := &Webhook{
		RepoID:       1,
		URL:          "https://example.com/webhook2",
		ContentType:  JSON,
		HookEvent:    &HookEvent{PushOnly: true},
		IsActive:     true,
		HookTaskType: GOGS,
	}
	err = webhook2.UpdateEvent()
	require.NoError(t, err)
	err = CreateWebhook(webhook2)
	require.NoError(t, err)
	t.Logf("创建 webhook2: URL=%s, ID=%d", webhook2.URL, webhook2.ID)

	t.Log("\n=== 测试1：编辑时修改为自己的 URL（应该允许）===")
	webhook1.URL = "https://example.com/webhook1/"
	t.Logf("将 webhook1 的 URL 从 \"https://example.com/webhook1\" 改为 \"%s\"", webhook1.URL)
	err = UpdateWebhook(webhook1)
	require.NoError(t, err)
	t.Log("结果：更新成功（只是规范化后相同，实际是同一个 webhook）")

	t.Log("\n=== 测试2：编辑时修改为另一个 webhook 的 URL（应该被拦截）===")
	webhook1.URL = "https://example.com/webhook2"
	t.Logf("将 webhook1 的 URL 改为 \"%s\"（与 webhook2 相同）", webhook1.URL)
	err = UpdateWebhook(webhook1)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	var duplicateErr ErrWebhookURLAlreadyExist
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "https://example.com/webhook2", duplicateErr.URL())

	t.Log("\n=== 测试3：编辑时修改为另一个 webhook 的 URL（只有大小写不同）===")
	webhook1.URL = "HTTPS://EXAMPLE.COM/webhook2"
	t.Logf("将 webhook1 的 URL 改为 \"%s\"（大小写不同）", webhook1.URL)
	err = UpdateWebhook(webhook1)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "HTTPS://EXAMPLE.COM/webhook2", duplicateErr.URL())

	t.Log("\n=== 测试4：编辑时修改为另一个 webhook 的 URL（只有末尾斜杠不同）===")
	webhook1.URL = "https://example.com/webhook2/"
	t.Logf("将 webhook1 的 URL 改为 \"%s\"（末尾斜杠不同）", webhook1.URL)
	err = UpdateWebhook(webhook1)
	require.Error(t, err)
	t.Logf("结果：被拦截，错误=%v", err)

	assert.True(t, IsErrWebhookURLAlreadyExist(err))
	assert.ErrorAs(t, err, &duplicateErr)
	t.Logf("冲突的 URL: %s", duplicateErr.URL())
	assert.Equal(t, "https://example.com/webhook2/", duplicateErr.URL())

	t.Log("\n=== 测试5：编辑时修改为完全新的 URL（应该允许）===")
	webhook1.URL = "https://example.com/webhook-new"
	t.Logf("将 webhook1 的 URL 改为 \"%s\"（新地址）", webhook1.URL)
	err = UpdateWebhook(webhook1)
	require.NoError(t, err)
	t.Log("结果：更新成功")

	t.Log("\n=== 编辑拦截测试全部完成 ===")
}
