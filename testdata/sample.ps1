# Delete log files that are older than a number of days.
param(
    [string]$Path = "C:\Logs",
    [int]$Days = 30
)

$limit = (Get-Date).AddDays(-$Days)
Get-ChildItem -Path $Path -Filter *.log |
    Where-Object { $_.LastWriteTime -lt $limit } |
    ForEach-Object {
        Write-Host "Removing $($_.Name)"
        Remove-Item $_.FullName
    }
