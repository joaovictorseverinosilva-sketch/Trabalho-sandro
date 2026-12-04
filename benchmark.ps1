$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $dados = go run ./cmd/benchmark
    if ($LASTEXITCODE -ne 0) { throw 'Falha na execucao do benchmark.' }
    $saida = Join-Path $PWD 'resultados.csv'
    [IO.File]::WriteAllLines($saida, [string[]]$dados, [Text.UTF8Encoding]::new($false))
    Write-Output $saida
} finally {
    Pop-Location
}
