-- Memory charged by calling f 10 times
local function used(f)
    local ctx = runtime.callcontext({kill={memory=100000}}, function()
        for i = 1, 10 do f() end
    end)
    return ctx.used.memory or 0
end

-- debug.getinfo charges the table it returns, like the equivalent table
-- constructor does.
print(used(function() return debug.getinfo(1, "") end) == used(function()
    return {name="", currentline=0, source=""}
end))
--> =true

-- Looking at a function charges no more than looking at a level of the stack:
-- no continuation is made for it.
local function lf() end
local level = used(function() return debug.getinfo(1) end)
print(used(function() return debug.getinfo(lf) end) == level)
--> =true
print(used(function() return debug.getinfo(print) end) == level)
--> =true
