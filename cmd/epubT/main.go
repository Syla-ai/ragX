package main

import (
    "flag"
    "fmt"

    epubX "github.com/Syla-ai/epubX"
)

func main() {
    // 定义命令行参数
    chapterNum := flag.Int("c", 1, "指定要读取的章节号（从1开始）")
    listChapters := flag.Bool("l", false, "列出所有章节")
    flag.Parse()

    // 打开 EPUB 文件
    reader, err := epubX.Open("/Users/taosu/Desktop/workspace/syla-ai/ragX/longzu.epub")
    if err != nil {
        panic(err)
    }
    defer reader.Close()

    // 如果是列出所有章节
    if *listChapters {
        chapters := reader.GetChapters()
        fmt.Println("章节列表:")
        fmt.Println("========================================")
        for _, ch := range chapters {
            fmt.Printf("%d. %s\n", ch.Index, ch.Title)
        }
        return
    }

    // 读取指定章节
    content, err := reader.GetChapterByIndex(*chapterNum)
    if err != nil {
        panic(err)
    }

    fmt.Printf("第 %d 章 章节名: %s\n", content.Index, content.Title)
    fmt.Println("章节内容:")
    fmt.Println(content.Text)
}