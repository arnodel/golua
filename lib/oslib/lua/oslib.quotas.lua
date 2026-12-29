-- Memory charged by calling f 10 times
local function used(f)
    local ctx = runtime.callcontext({kill={memory=100000}}, function()
        for i = 1, 10 do f() end
    end)
    return ctx.used.memory or 0
end

-- os.date("*t") charges the table it returns, like the equivalent table
-- constructor does.
print(used(function() return os.date("!*t", 0) end) == used(function()
    return {year=1970, month=1, day=1, hour=0, min=0, sec=0, wday=5, yday=1, isdst=false}
end))
--> =true

-- os.date charges CPU for the format it reads, and more for each directive in
-- it, as formatting a part of the date is more work than copying a character.
local text = ("a"):rep(4000)
local directives = ("%d"):rep(100)
print((runtime.callcontext({kill={cpu=500}}, os.date, text)))
--> =killed
print((runtime.callcontext({kill={cpu=2000}}, os.date, text)))
--> =done
print((runtime.callcontext({kill={cpu=2000}}, os.date, directives)))
--> =killed
print((runtime.callcontext({kill={cpu=20000}}, os.date, directives)))
--> =done
print(runtime.callcontext({kill={cpu=1000}}, os.date, "!%Y-%m-%d %H:%M:%S", 0))
--> =done	1970-01-01 00:00:00

-- It charges memory for the string it returns, which can be much longer than
-- the format.
print((runtime.callcontext({kill={memory=2000}}, os.date, ("%c"):rep(100))))
--> =killed
print((runtime.callcontext({kill={memory=4000}}, os.date, ("%c"):rep(100))))
--> =done
