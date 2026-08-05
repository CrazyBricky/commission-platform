package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/crizybrick/commission-platform/internal/models"
	"github.com/crizybrick/commission-platform/internal/pkg/jwt"
	"github.com/crizybrick/commission-platform/internal/testutil"
)

// TestGetArtistsExcludesDirectoryInvisible 测试画师名录排除 directory_visible=false 的用户
func TestGetArtistsExcludesDirectoryInvisible(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 正常画师
	_, err := testutil.CreateTestUser(db, 2603130001, models.UserRoleArtist, "visible_artist@test.com")
	assert.NoError(t, err, "创建可见画师失败")

	// 被移出名录的画师
	hiddenEmail := "hidden_artist@test.com"
	hiddenArtist := &models.User{
		UID:              2603130002,
		Role:             models.UserRoleArtist,
		Email:            &hiddenEmail,
		Nickname:         "HiddenArtist",
		Slug:             "2603130002",
		IsActive:         true,
		ArtistVerified:   true,
		ArtistStatus:     models.ArtistStatusApproved,
		DirectoryVisible: false,
	}
	// 通过 Updates 写入 false，避免 default:true 标签将零值替换为默认值
	err = db.Create(hiddenArtist).Error
	assert.NoError(t, err, "创建隐藏画师失败")
	err = db.Model(hiddenArtist).Update("directory_visible", false).Error
	assert.NoError(t, err, "设置 directory_visible=false 失败")

	w := testutil.MakeRequest(router, "GET", "/api/v1/artists", "", "")
	assert.Equal(t, http.StatusOK, w.Code, "查询画师名录应成功，响应: "+w.Body.String())

	var resp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				UID      int64  `json:"uid"`
				Nickname string `json:"nickname"`
			} `json:"list"`
			Total int64 `json:"total"`
		} `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err, "解析响应失败")

	for _, item := range resp.Data.List {
		assert.NotEqual(t, int64(2603130002), item.UID, "directory_visible=false 的画师不应出现在名录中")
	}
	assert.Equal(t, int64(1), resp.Data.Total, "名录中应只剩 1 位可见画师")
}

// TestGetGalleryReturnsPlatformWorks 测试公开画廊按排序返回平台精选作品
func TestGetGalleryReturnsPlatformWorks(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 平台作品与画师作品无关联，画师作品不应出现在画廊中
	artist, err := testutil.CreateTestUser(db, 2603131001, models.UserRoleArtist, "gallery_artist@test.com")
	assert.NoError(t, err, "创建画师失败")
	assert.NoError(t, db.Create(&models.ArtistWork{
		ArtistID: artist.UID, Title: "画师作品", ImageURL: "https://example.com/artist.png", Category: "avatar", IsActive: true,
	}).Error, "创建画师作品失败")

	// 平台精选作品：sort_order 越小越靠前，相同 sort_order 按创建时间倒序
	workB := &models.PlatformWork{ImageURL: "https://example.com/b.png", Intro: "作品B", SortOrder: 2}
	assert.NoError(t, db.Create(workB).Error, "创建平台作品B失败")
	workA := &models.PlatformWork{ImageURL: "https://example.com/a.png", Intro: "作品A", SortOrder: 1}
	assert.NoError(t, db.Create(workA).Error, "创建平台作品A失败")

	w := testutil.MakeRequest(router, "GET", "/api/v1/gallery", "", "")
	assert.Equal(t, http.StatusOK, w.Code, "查询公开画廊应成功，响应: "+w.Body.String())

	var resp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				ID        uint64 `json:"id"`
				ImageURL  string `json:"image_url"`
				Intro     string `json:"intro"`
				SortOrder int    `json:"sort_order"`
			} `json:"list"`
			Total    int64 `json:"total"`
			Page     int   `json:"page"`
			PageSize int   `json:"page_size"`
		} `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err, "解析响应失败")

	assert.Equal(t, int64(2), resp.Data.Total, "画廊应只包含 2 件平台作品")
	assert.Equal(t, 12, resp.Data.PageSize, "默认分页大小应为 12")
	if assert.Len(t, resp.Data.List, 2, "画廊应返回 2 件平台作品") {
		assert.Equal(t, workA.ID, resp.Data.List[0].ID, "sort_order 小的作品应排在前面")
		assert.Equal(t, workB.ID, resp.Data.List[1].ID)
		assert.Equal(t, "作品A", resp.Data.List[0].Intro, "返回应包含作品介绍")
	}
}

// TestAdminEndpointsRejectNonAdmin 测试管理端点拒绝非管理员（403）与未登录（401）
func TestAdminEndpointsRejectNonAdmin(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 普通用户
	userUID := int64(2603132001)
	_, err := testutil.CreateTestUser(db, userUID, models.UserRoleClient, "non_admin@test.com")
	assert.NoError(t, err, "创建普通用户失败")
	userToken := jwt.GenerateTestToken(userUID, models.UserRoleClient)

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{"GET", "/api/v1/admin/works", ""},
		{"POST", "/api/v1/admin/works", `{"image_url":"https://example.com/a.png","intro":"介绍"}`},
		{"DELETE", "/api/v1/admin/works/1", ""},
		{"GET", "/api/v1/admin/theme-presets", ""},
		{"POST", "/api/v1/admin/theme-presets", `{"name":"测试"}`},
		{"PATCH", fmt.Sprintf("/api/v1/admin/users/%d/directory", userUID), `{"directory_visible": false}`},
	}

	for _, tc := range cases {
		w := testutil.MakeRequest(router, tc.method, tc.path, tc.body, userToken)
		assert.Equal(t, http.StatusForbidden, w.Code, "%s %s 应拒绝非管理员，响应: %s", tc.method, tc.path, w.Body.String())

		// 未登录应返回 401
		wNoAuth := testutil.MakeRequest(router, tc.method, tc.path, tc.body, "")
		assert.Equal(t, http.StatusUnauthorized, wNoAuth.Code, "%s %s 应拒绝未登录请求，响应: %s", tc.method, tc.path, wNoAuth.Body.String())
	}
}

// TestAdminPlatformWorkCRUD 测试平台精选作品管理：新增/校验/删除及公开画廊联动
func TestAdminPlatformWorkCRUD(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 管理员
	adminUID := int64(2603139998)
	_, err := testutil.CreateTestUser(db, adminUID, models.UserRoleAdmin, "works_admin@test.com")
	assert.NoError(t, err, "创建管理员失败")
	adminToken := jwt.GenerateTestToken(adminUID, models.UserRoleAdmin)

	// 1. 缺少必填字段应返回 400
	wBad := testutil.MakeRequest(router, "POST", "/api/v1/admin/works", `{"image_url":"https://example.com/a.png"}`, adminToken)
	assert.Equal(t, http.StatusBadRequest, wBad.Code, "缺少 intro 应返回 400，响应: "+wBad.Body.String())

	wBad2 := testutil.MakeRequest(router, "POST", "/api/v1/admin/works", `{"intro":"只有介绍"}`, adminToken)
	assert.Equal(t, http.StatusBadRequest, wBad2.Code, "缺少 image_url 应返回 400，响应: "+wBad2.Body.String())

	// 2. 正常创建（本站 /uploads 相对路径也应放行）
	createReq := `{"image_url":"/uploads/files/demo.png","intro":"平台精选作品","sort_order":3}`
	w := testutil.MakeRequest(router, "POST", "/api/v1/admin/works", createReq, adminToken)
	assert.Equal(t, http.StatusOK, w.Code, "创建平台作品应成功，响应: "+w.Body.String())

	var createResp struct {
		Code int `json:"code"`
		Data struct {
			ID       uint64 `json:"id"`
			ImageURL string `json:"image_url"`
			Intro    string `json:"intro"`
		} `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &createResp)
	assert.NoError(t, err, "解析创建响应失败")
	assert.Equal(t, 0, createResp.Code, "业务状态码应为0表示成功")
	assert.NotZero(t, createResp.Data.ID, "新建作品应分配 ID")
	assert.Equal(t, "/uploads/files/demo.png", createResp.Data.ImageURL)

	// 3. 管理端列表应包含新作品
	wList := testutil.MakeRequest(router, "GET", "/api/v1/admin/works", "", adminToken)
	assert.Equal(t, http.StatusOK, wList.Code, "查询作品列表应成功，响应: "+wList.Body.String())
	assert.Contains(t, wList.Body.String(), "平台精选作品", "管理端列表应包含新创建的作品")

	// 4. 公开画廊应能查到
	wGallery := testutil.MakeRequest(router, "GET", "/api/v1/gallery", "", "")
	assert.Equal(t, http.StatusOK, wGallery.Code)
	assert.Contains(t, wGallery.Body.String(), "平台精选作品", "公开画廊应包含新创建的作品")

	// 5. 删除后公开画廊不再包含
	wDel := testutil.MakeRequest(router, "DELETE", fmt.Sprintf("/api/v1/admin/works/%d", createResp.Data.ID), "", adminToken)
	assert.Equal(t, http.StatusOK, wDel.Code, "删除作品应成功，响应: "+wDel.Body.String())

	wGallery2 := testutil.MakeRequest(router, "GET", "/api/v1/gallery", "", "")
	assert.Equal(t, http.StatusOK, wGallery2.Code)
	assert.NotContains(t, wGallery2.Body.String(), "平台精选作品", "删除后公开画廊不应再包含该作品")

	// 6. 删除不存在的作品应返回 404
	wDel404 := testutil.MakeRequest(router, "DELETE", fmt.Sprintf("/api/v1/admin/works/%d", createResp.Data.ID), "", adminToken)
	assert.Equal(t, http.StatusNotFound, wDel404.Code, "删除不存在的作品应返回 404，响应: "+wDel404.Body.String())
}

// TestAdminThemePresetCRUD 测试主题预设管理 CRUD 正常流程
func TestAdminThemePresetCRUD(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 管理员
	adminUID := int64(2603139999)
	_, err := testutil.CreateTestUser(db, adminUID, models.UserRoleAdmin, "preset_admin@test.com")
	assert.NoError(t, err, "创建管理员失败")
	adminToken := jwt.GenerateTestToken(adminUID, models.UserRoleAdmin)

	// 1. 创建主题预设
	createReq := `{
		"name": "测试主题",
		"primary_color": "#112233",
		"primary_dark": "#0A1B2C",
		"secondary_color": "#334455",
		"accent_color": "#445566",
		"bg_light": "#F0F0F0",
		"sort_order": 99
	}`
	w := testutil.MakeRequest(router, "POST", "/api/v1/admin/theme-presets", createReq, adminToken)
	assert.Equal(t, http.StatusCreated, w.Code, "创建主题预设应成功，响应: "+w.Body.String())

	var createResp struct {
		Code int `json:"code"`
		Data struct {
			ID   uint64 `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &createResp)
	assert.NoError(t, err, "解析创建响应失败")
	assert.Equal(t, 0, createResp.Code, "业务状态码应为0表示成功")
	assert.NotZero(t, createResp.Data.ID, "新建预设应分配 ID")

	// 2. 非法颜色应被拒绝
	badReq := `{"name": "坏主题", "primary_color": "红色"}`
	wBad := testutil.MakeRequest(router, "POST", "/api/v1/admin/theme-presets", badReq, adminToken)
	assert.Equal(t, http.StatusBadRequest, wBad.Code, "非法颜色应返回 400，响应: "+wBad.Body.String())

	// 3. 管理端列表应包含新预设
	wList := testutil.MakeRequest(router, "GET", "/api/v1/admin/theme-presets", "", adminToken)
	assert.Equal(t, http.StatusOK, wList.Code, "查询预设列表应成功，响应: "+wList.Body.String())

	var listResp struct {
		Code int `json:"code"`
		Data struct {
			List []struct {
				ID   uint64 `json:"id"`
				Name string `json:"name"`
			} `json:"list"`
		} `json:"data"`
	}
	err = json.Unmarshal(wList.Body.Bytes(), &listResp)
	assert.NoError(t, err, "解析列表响应失败")

	found := false
	for _, item := range listResp.Data.List {
		if item.ID == createResp.Data.ID {
			found = true
			assert.Equal(t, "测试主题", item.Name)
		}
	}
	assert.True(t, found, "管理端列表应包含新创建的预设")

	// 4. 公开接口也应能查到（默认启用）
	wPublic := testutil.MakeRequest(router, "GET", "/api/v1/theme-presets", "", "")
	assert.Equal(t, http.StatusOK, wPublic.Code, "公开查询预设列表应成功，响应: "+wPublic.Body.String())
	assert.Contains(t, wPublic.Body.String(), "测试主题", "公开列表应包含新创建的启用预设")

	// 5. 删除后公开列表不再包含
	wDel := testutil.MakeRequest(router, "DELETE", fmt.Sprintf("/api/v1/admin/theme-presets/%d", createResp.Data.ID), "", adminToken)
	assert.Equal(t, http.StatusOK, wDel.Code, "删除预设应成功，响应: "+wDel.Body.String())

	wPublic2 := testutil.MakeRequest(router, "GET", "/api/v1/theme-presets", "", "")
	assert.Equal(t, http.StatusOK, wPublic2.Code)
	assert.NotContains(t, wPublic2.Body.String(), "测试主题", "删除后公开列表不应再包含该预设")
}

// TestGetSiteHomeExposesPlatformTheme 测试站点主页配置暴露 platform_theme
func TestGetSiteHomeExposesPlatformTheme(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := SetupTestRouter(db)

	// 管理员 + 初始站点配置
	adminUID := int64(2603139997)
	_, err := testutil.CreateTestUser(db, adminUID, models.UserRoleAdmin, "theme_admin@test.com")
	assert.NoError(t, err, "创建管理员失败")
	adminToken := jwt.GenerateTestToken(adminUID, models.UserRoleAdmin)

	assert.NoError(t, db.Create(&models.SiteConfig{SiteName: "测试站点"}).Error, "创建站点配置失败")

	// 1. 未配置 platform_theme 时响应不应包含该键
	wBefore := testutil.MakeRequest(router, "GET", "/api/v1/site/home", "", "")
	assert.Equal(t, http.StatusOK, wBefore.Code, "查询站点主页配置应成功，响应: "+wBefore.Body.String())
	assert.NotContains(t, wBefore.Body.String(), "platform_theme", "未配置时不应出现 platform_theme 键")

	// 2. 通过 extra_config 写入 platform_theme
	patchReq := `{
		"extra_config": {
			"platform_theme": {
				"name": "森林绿",
				"primary_color": "#4A6B4A",
				"primary_dark": "#3A563A",
				"secondary_color": "#6B8E6B",
				"accent_color": "#8FAE8F",
				"bg_light": "#F4F7F4"
			}
		}
	}`
	wPatch := testutil.MakeRequest(router, "PATCH", "/api/v1/admin/site-config", patchReq, adminToken)
	assert.Equal(t, http.StatusOK, wPatch.Code, "更新站点配置应成功，响应: "+wPatch.Body.String())

	// 3. 公开主页配置应暴露 platform_theme
	wAfter := testutil.MakeRequest(router, "GET", "/api/v1/site/home", "", "")
	assert.Equal(t, http.StatusOK, wAfter.Code, "查询站点主页配置应成功，响应: "+wAfter.Body.String())

	var resp struct {
		Code int `json:"code"`
		Data struct {
			PlatformTheme map[string]interface{} `json:"platform_theme"`
		} `json:"data"`
	}
	err = json.Unmarshal(wAfter.Body.Bytes(), &resp)
	assert.NoError(t, err, "解析响应失败")
	if assert.NotNil(t, resp.Data.PlatformTheme, "配置后应暴露 platform_theme") {
		assert.Equal(t, "森林绿", resp.Data.PlatformTheme["name"])
		assert.Equal(t, "#4A6B4A", resp.Data.PlatformTheme["primary_color"])
		assert.Equal(t, "#F4F7F4", resp.Data.PlatformTheme["bg_light"])
	}
}
