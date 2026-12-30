# Builds the local voice engine (transcribe.cpp, MIT) from a pinned commit.
# Needs git, CMake and the Visual Studio C++ tools.
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$commit = 'fcdf11ce393741db1bf7a84c9d3b6d74c6684866' # v0.6.0

function Invoke-CheckedTool([string] $Program, [string[]] $Arguments) {
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}

$root = Join-Path $PSScriptRoot '..'
$source = Join-Path $root 'dist\transcribe.cpp'
if (!(Test-Path (Join-Path $source '.git'))) {
    Invoke-CheckedTool 'git' @('init','-q',$source)
    Invoke-CheckedTool 'git' @('-C',$source,'remote','add','origin','https://github.com/handy-computer/transcribe.cpp')
}
Invoke-CheckedTool 'git' @('-C',$source,'fetch','-q','--depth','1','origin',$commit)
Invoke-CheckedTool 'git' @('-C',$source,'checkout','-q','--detach',$commit)
$build = Join-Path $source 'build'
# Static runtime and no OpenMP: the program needs no extra DLL on a clean system.
Invoke-CheckedTool 'cmake' @('-S',$source,'-B',$build,'-A','x64','-DBUILD_SHARED_LIBS=OFF','-DGGML_NATIVE=OFF','-DGGML_OPENMP=OFF','-DCMAKE_POLICY_DEFAULT_CMP0091=NEW','-DCMAKE_MSVC_RUNTIME_LIBRARY=MultiThreaded','-DTRANSCRIBE_BUILD_EXAMPLES=ON')
Invoke-CheckedTool 'cmake' @('--build',$build,'--config','Release','--target','transcribe-cli','--parallel')
$program = Get-ChildItem -Path $build -Recurse -Filter 'transcribe-cli.exe' | Select-Object -First 1
if ($null -eq $program) { throw 'The voice engine was not produced.' }
Copy-Item -LiteralPath $program.FullName -Destination (Join-Path $root 'dist\transcribe-cli.exe') -Force
