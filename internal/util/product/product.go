package product

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
)

// GenerateProductCode 生成产品编号
// 规则：如果code为空，则自动生成 SN-0000001 (SN + 7位数字ID)
// 如果生成的编号已存在，则递增查找下一个可用编号
// 参数：
//   - ctx: 上下文
//   - tx: 数据库事务对象
//   - productId: 产品ID
//   - code: 用户提供的产品编号，如果为空则自动生成
//
// 返回：
//   - string: 最终使用的产品编号（用户提供的或自动生成的）
//   - error: 错误信息
func GenerateProductCode(ctx context.Context, tx gdb.TX, productId int64, code string) (string, error) {
	// 如果用户已经提供了产品编号，直接返回
	if code != "" {
		return code, nil
	}

	// 自动生成产品编号，从 productId 开始查找可用编号
	// 最多尝试 10000 次，避免无限循环
	maxAttempts := 10000
	startNum := productId

	for i := 0; i < maxAttempts; i++ {
		// 生成候选编号：SN-0000001 (SN + 7位数字)
		candidateCode := fmt.Sprintf("SN-%07d", startNum)

		// 检查编号是否已存在
		count, err := tx.Model("product").
			Where("code", candidateCode).
			Where("status", 1).
			Count()
		if err != nil {
			return "", err
		}

		// 如果编号不存在，使用这个编号
		if count == 0 {
			// 更新产品表的code字段
			_, err = tx.Model("product").
				Where("id", productId).
				Update(map[string]interface{}{
					"code": candidateCode,
				})
			if err != nil {
				return "", err
			}

			return candidateCode, nil
		}

		// 如果编号已存在，递增继续查找
		startNum++
	}

	// 如果尝试了 maxAttempts 次仍未找到可用编号，返回错误
	return "", fmt.Errorf("无法生成唯一的产品编号，已尝试 %d 次", maxAttempts)
}
