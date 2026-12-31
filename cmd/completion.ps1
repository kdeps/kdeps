# PowerShell completion for kdeps

[scriptblock]${__kdepsCompleterBlock} = {
    param($WordToComplete, $CommandAst, $CursorPosition)

    # The words of the line up to the cursor, as kdeps gets them: a word in
    # quotes is one word, also when its last quote is not there yet.
    $Words = @()
    $Quote = ''
    $InWord = $false
    foreach ($Element in $CommandAst.CommandElements) {
        $From = $Element.Extent.StartOffset
        $To = $Element.Extent.EndOffset
        if ($From -ge $CursorPosition) { break }
        $Raw = $Element.Extent.Text
        $InWord = $To -ge $CursorPosition
        if ($To -gt $CursorPosition) {
            $Raw = $Raw.Substring(0, $CursorPosition - $From)
            $Words += $Raw -replace '^[''"]', ''
        } elseif ($Element -is [System.Management.Automation.Language.StringConstantExpressionAst] -or
            $Element -is [System.Management.Automation.Language.ExpandableStringExpressionAst]) {
            $Words += $Element.Value
        } else {
            $Words += $Raw
        }
        if ($InWord -and $Raw -match '^[''"]') { $Quote = $Raw.Substring(0, 1) }
    }
    if (-not $InWord) { $Words += '' }
    $Word = $Words[-1]

    # A flag with its value (--type=api): kdeps answers with the value alone.
    $Flag = ''
    if ($Quote -eq '' -and $Word -match '^(--[^=]+=)(.*)$') {
        $Flag = $Matches[1]
        $Word = $Matches[2]
    }

    $Program = $CommandAst.GetCommandName()
    $Request = @('@COMPLETE@') + @($Words | Select-Object -Skip 1)
    # Before 7.3, PowerShell drops an empty argument and the quotes in one.
    if ($PSVersionTable.PSVersion -lt [version]'7.3.0' -or $PSNativeCommandArgumentPassing -eq 'Legacy') {
        $Request = @($Request | ForEach-Object { if ($_ -eq '') { '""' } else { $_ -replace '"', '\"' } })
    }
    ${env:KDEPS_ACTIVE_HELP} = 0
    $ExitCode = $global:LASTEXITCODE
    $Out = @(& $Program @Request 2>$null)
    $global:LASTEXITCODE = $ExitCode
    if ($Out.Length -eq 0 -or $Out[-1] -notmatch '^:(\d+)$') { return }
    $Directive = [int]$Matches[1]
    $Lines = @($Out | Select-Object -First ($Out.Length - 1))

    $DirectiveError = 1
    $DirectiveNoSpace = 2
    $DirectiveNoFiles = 4
    $DirectiveFileEndings = 8
    $DirectiveFolders = 16
    $DirectiveKeepOrder = 32
    if ($Directive -band $DirectiveError) { return }
    # Constrained PowerShell cannot make completion results: texts do.
    $Full = $ExecutionContext.SessionState.LanguageMode -eq 'FullLanguage'

    if ($Directive -band ($DirectiveFileEndings -bor $DirectiveFolders)) {
        if (-not $Full) { return }
        $Endings = @()
        if ($Directive -band $DirectiveFileEndings) {
            $Endings = @($Lines | ForEach-Object { '.' + $_.TrimStart('.') })
        }
        $Files = @([System.Management.Automation.CompletionCompleters]::CompleteFilename($Word) | Where-Object {
                $_.ResultType -eq 'ProviderContainer' -or
                $Endings -contains [System.IO.Path]::GetExtension($_.ListItemText)
            })
        # An empty text: PowerShell must not go on and offer every file.
        if ($Files.Length -eq 0) { return '' }
        $Files | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new(
                $Flag + $_.CompletionText, $_.ListItemText, $_.ResultType, $_.ToolTip)
        }
        return
    }

    $Values = @($Lines | ForEach-Object {
            $Name, $About = $_.Split("`t", 2)
            if (-not $About) { $About = $Name }
            [PSCustomObject]@{ Name = $Name; About = $About }
        } | Where-Object { $_.Name.StartsWith($Word, 'OrdinalIgnoreCase') })
    if (-not ($Directive -band $DirectiveKeepOrder)) {
        $Values = @($Values | Sort-Object -Property Name)
    }
    if ($Values.Length -eq 0) {
        if ($Directive -band $DirectiveNoFiles) { return '' }
        return
    }

    # Tab lists the values (Complete), opens a menu (MenuComplete), or puts in
    # one value after the other (TabCompleteNext, as on Windows). Only the
    # last one keeps the cursor on the word.
    $Mode = (Get-PSReadLineKeyHandler | Where-Object { $_.Key -eq 'Tab' }).Function
    $End = ''
    if (-not ($Directive -band $DirectiveNoSpace)) {
        $End = $Quote
        if ($Mode -eq 'Complete' -or $Mode -eq 'MenuComplete') { $End += ' ' }
    }
    $Longest = ($Values | ForEach-Object { $_.Name.Length } | Measure-Object -Maximum).Maximum
    $Values | ForEach-Object {
        $Name = $_.Name
        if ($Quote -eq "'") {
            $Text = $Name -replace "'", "''"
        } elseif ($Quote -eq '"') {
            $Text = $Name -replace '["`$]', '`$&'
        } else {
            $Text = $Name -replace '[\s#@$;,''{}()"`|<>&]', '`$&'
        }
        $Text = $Quote + $Flag + $Text + $End
        $Item = $Name
        if ($Mode -eq 'Complete' -and $_.About -ne $Name) {
            $Item = $Name.PadRight($Longest) + '  (' + $_.About + ')'
        }
        if ($Full) {
            [System.Management.Automation.CompletionResult]::new($Text, $Item, 'ParameterValue', $_.About)
        } else {
            $Text
        }
    }
}

Register-ArgumentCompleter -CommandName 'kdeps' -ScriptBlock ${__kdepsCompleterBlock}
