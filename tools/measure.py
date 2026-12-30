"""Run from the repository root on Linux. One process per workload."""
import os
import pathlib
import platform
import re
import statistics
import subprocess
import tempfile

def run():
    print(platform.platform(), subprocess.check_output(["go","version"],text=True).strip())
    print(next(x for x in open("/proc/cpuinfo") if "model name" in x).strip())
    print("Logical CPUs",len(os.sched_getaffinity(0)))
    print(open("/proc/meminfo").readlines()[:3])
    with tempfile.TemporaryDirectory() as tmp:
        exe = pathlib.Path(tmp)/"review.test"
        subprocess.run(["go","test","-c","-tags","webkit2_41","-o",exe,"."],check=True)
        for case in ("Text","Archive","Inventory","Pack","History"):
            with tempfile.TemporaryFile() as output:
                cmd = [exe,"-test.run=^$","-test.bench=^Benchmark"+case+"$",
                       "-test.benchmem","-test.count=3","-test.benchtime=500ms"]
                with subprocess.Popen(cmd,stdout=output,stderr=subprocess.STDOUT) as proc:
                    _,status,usage = os.wait4(proc.pid,0)
                    proc.returncode = os.waitstatus_to_exitcode(status)
                output.seek(0)
                log=output.read().decode()
                print(log,flush=True)
                if proc.returncode: raise RuntimeError(case)
                rows=re.findall(r"([\d.]+) ns/op.*?(\d+) B/op\s+(\d+) allocs/op",log)
                if len(rows)!=3: raise ValueError(case)
                ns,space,allocs=(statistics.median(map(float,col)) for col in zip(*rows))
                print(f"MEDIAN {case} {ns/1e6:.4f} ms {space:.0f} bytes {allocs:.0f} allocations "
                      f"RSS {usage.ru_maxrss/1024:.1f} MiB CPU {usage.ru_utime+usage.ru_stime:.2f} s",flush=True)

if __name__ == "__main__":
    run()
