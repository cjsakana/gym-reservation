package flag

import (
	"errors"
	"fmt"
	"golang.org/x/term"
	"grs/model/database"
	"grs/utils"
	"syscall"
)

// Reset 重置密码
func Reset() error {
	var user database.User

	// 提示用户输入邮箱
	fmt.Print("Enter email: ")
	// 读取用户输入的邮箱
	var email string
	_, err := fmt.Scanln(&email)
	if err != nil {
		return fmt.Errorf("failed to read email: %w", err)
	}
	user.Email = email

	// 获取标准输入的文件描述符
	fd := int(syscall.Stdin)
	// 关闭回显，确保密码不会在终端显示
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer term.Restore(fd, oldState) // 恢复终端状态

	// 提示用户输入密码
	fmt.Print("Enter password: ")
	// 读取第一次输入的密码
	password, err := ReadPassword()
	fmt.Println()
	if err != nil {
		return err
	}

	// 提示用户再次输入密码进行确认
	fmt.Print("Confirm password: ")
	// 读取第二次输入的密码
	rePassword, err := ReadPassword()
	fmt.Println()
	if err != nil {
		return err
	}

	// 检查两次密码输入是否一致
	if password != rePassword {
		return errors.New("passwords do not match")
	}

	// 检查密码长度是否符合要求
	if len(password) < 6 || len(password) > 20 {
		return errors.New("password length should be between 6 and 20 characters")
	}

	// 填充用户数据
	user.Password = utils.BcryptHash(password)

	// 在数据库中创建管理员用户
	userModel := database.UserModel{}
	if err = userModel.Update(&user); err != nil {
		return err
	}

	return nil
}
