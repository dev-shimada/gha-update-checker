# gha-update-checker

GitHub ActionsのYAMLファイルを読み込み、使用されているアクションのバージョンが最新かどうかをチェックするCLIツールです。

## 機能

- GitHub Actions workflowファイル（YAML）のパース
- 使用されているアクションの検出
- GitHub APIを使用した最新バージョンの取得
- 古いバージョンのアクションの検出と報告

## プロジェクト構造

```
.
├── cmd/
│   └── gha-update-checker/    # CLIエントリーポイント
│       └── main.go
├── internal/
│   ├── parser/                # YAMLパーサー
│   │   ├── parser.go
│   │   └── parser_test.go
│   └── checker/               # バージョンチェッカー
│       ├── checker.go
│       └── checker_test.go
├── testdata/                  # テスト用サンプルデータ
│   └── sample-workflow.yml
├── go.mod
└── README.md
```

## インストール

```bash
go mod download
go build -o bin/gha-update-checker ./cmd/gha-update-checker
```

## 使い方

単一のworkflowファイルをチェック：

```bash
./bin/gha-update-checker -file .github/workflows/ci.yml
```

ディレクトリ内のすべてのworkflowファイルをチェック：

```bash
./bin/gha-update-checker -file .github/workflows
```

## テストの実行

すべてのテストを実行：

```bash
go test ./...
```

詳細出力でテストを実行：

```bash
go test -v ./...
```

ネットワークが必要なテストをスキップ：

```bash
go test -short ./...
```

## 出力例

```
Found 2 outdated action(s):

  actions/checkout
    Current: v3
    Latest:  v4
    File:    .github/workflows/ci.yml

  actions/setup-go
    Current: v4
    Latest:  v5
    File:    .github/workflows/ci.yml
```

すべてのアクションが最新の場合：

```
✓ All actions are up to date!
```

## 開発

### 依存関係の追加

```bash
go get <package>
go mod tidy
```

### 新しいテストの追加

`internal/parser/parser_test.go`または`internal/checker/checker_test.go`にテストケースを追加してください。

## TODO

- [ ] より正確なセマンティックバージョン比較の実装
- [ ] GitHub APIトークンのサポート（レート制限対策）
- [ ] 並列処理によるチェックの高速化
- [ ] JSON/YAML形式での結果出力
- [ ] CI/CDでの使用を想定した終了コードの最適化
