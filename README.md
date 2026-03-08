# ytmd

YouTube動画の字幕（トランスクリプト）を取得し、Markdownとして出力するCLIツール。

## Install

```bash
go install github.com/shimabukuromeg/ytmd/cmd/ytmd@latest
```

## Usage

```bash
# 字幕をMarkdownとして標準出力
ytmd "https://www.youtube.com/watch?v=VIDEO_ID"

# ファイルに保存
ytmd "https://www.youtube.com/watch?v=VIDEO_ID" -o output.md

# 英語の字幕を取得（デフォルトは日本語）
ytmd "https://www.youtube.com/watch?v=VIDEO_ID" -l en

# タイムスタンプ付きで出力
ytmd "https://www.youtube.com/watch?v=VIDEO_ID" -t
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | - | 出力ファイルパス |
| `--lang` | `-l` | `ja` | 字幕の言語 |
| `--timestamps` | `-t` | `false` | タイムスタンプを含める |

指定した言語の字幕が見つからない場合、自動的に英語（`en`）にフォールバックします。

## Claude Code Skill

Claude Code のスキルとして利用できます。インストールすると「文字起こしして」「字幕を取得して」等の自然な指示で `ytmd` を呼び出せるようになります。

```bash
npx skills add shimabukuromeg/ytmd -g
```
