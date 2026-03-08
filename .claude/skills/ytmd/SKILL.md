---
name: ytmd
description: |
  YouTube動画の字幕・文字起こしをMarkdownファイルとして取得する。
  Use when the user wants to: (1) YouTube動画の文字起こしを取得, (2) 動画の字幕をMarkdownに変換,
  (3) 動画の内容をテキスト化. Triggers on: "文字起こしして", "字幕を取得", "動画の内容を取得",
  "transcriptを取得", "ytmd", "YouTube文字起こし", "この動画のテキスト".
---

# ytmd — YouTube Transcript to Markdown CLI

## Prerequisites

- `ytmd` binary installed (`go install github.com/shimabukuromeg/ytmd/cmd/ytmd@latest`)

Verify setup: `ytmd --help`

## Commands

```
ytmd <youtube-url>                # 字幕をMarkdownとして標準出力
ytmd <youtube-url> -o out.md      # ファイルに保存
ytmd <youtube-url> -l en          # 言語指定（デフォルト: ja）
ytmd <youtube-url> -t             # タイムスタンプ付きで出力
ytmd <youtube-url> -t -o out.md   # タイムスタンプ付きでファイル保存
```

## Output Format

```markdown
# 動画タイトル

字幕テキストがここに出力される...
```

タイムスタンプ付き（`-t`）の場合:

```markdown
# 動画タイトル

[00:00] 最初のセグメント
[00:15] 次のセグメント
...
```

## Workflow

1. ユーザーからYouTube URLを受け取る
2. `ytmd "<url>"` を実行（URLはクォートで囲む）
3. 出力先の指定があれば `-o <path>` を付ける
4. 結果を確認し、必要に応じてユーザーに共有

## Rules

- URLは必ずダブルクォートで囲んで実行する（`&` 等のシェル特殊文字対策）
- 出力先ファイルパスはユーザーに確認してから指定する
- デフォルト言語は日本語（`ja`）。英語の動画の場合は `-l en` を使う
- 字幕が取得できない場合はその旨をユーザーに伝える
