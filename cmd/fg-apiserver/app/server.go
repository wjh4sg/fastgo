package app

import (
    "fmt"
    "encoding/json"  // 修复：缩进统一
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
    "github.com/onexstack/fastgo/cmd/fg-apiserver/app/options"
)

var configFile string // 配置文件路径

// NewFastGOCommand 创建一个 *cobra.Command 对象，用于启动应用程序.
func NewFastGOCommand() *cobra.Command {
    opts := options.NewServerOptions()

    cmd := &cobra.Command{
        Use: "fg-apiserver", // 保留逗号
        Short: "A very lightweight full go project", // 新增逗号
        Long: `A very lightweight full go project, designed to help beginners quickly
        learn Go project development.`, // 保留逗号
        SilenceUsage: true, // 新增逗号
        RunE: func(cmd *cobra.Command, args []string) error { // 修复：去掉 ] 和 ) 之间的空格
            if err := viper.Unmarshal(opts); err != nil {
                return err
            }
            if err := opts.Validate(); err != nil {
                return err
            }
            fmt.Printf("Read MySQL host from Viper: %s\n\n", viper.GetString("mysql.host"))
            jsonData, _ := json.MarshalIndent(opts, "", "  ")
            fmt.Println(string(jsonData))
            return nil
        },
        Args: cobra.NoArgs, // 保留逗号
    }

    // 以下两行调用了未定义的函数（onInitialize/filePath），编译会报「undefined」，但不属于语法错
    cobra.OnInitialize(onInitialize)
    cmd.PersistentFlags().StringVarP(&configFile, "config", "c", filePath(), "Path to the fg-apiserver configuration file.")

    return cmd
}