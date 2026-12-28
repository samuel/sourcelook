<#
.SYNOPSIS
    Convert a temperature to Celsius.
#>
function ConvertTo-Celsius {
    [CmdletBinding()]
    param([Parameter(Mandatory)][double]$Fahrenheit)
    return ($Fahrenheit - 32) * 5 / 9
}

Export-ModuleMember -Function ConvertTo-Celsius
