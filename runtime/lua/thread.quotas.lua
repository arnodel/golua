local ctx, co = runtime.callcontext({kill={cpu=1000}}, coroutine.create, function (n)
    while true do
        local d = 0
        while n > 0 do
            n = n - 1
            d = d + 2
        end
        n = coroutine.yield(d)
    end
end)

-- coroutines are resumed in the context of the resume call, see below: the cpu
-- limit of 10000 is applied on each resume call

print(runtime.callcontext({kill={cpu=10000}}, coroutine.resume, co, 100))
--> =done	true	200

print(runtime.callcontext({kill={cpu=10000}}, coroutine.resume, co, 500))
--> =done	true	1000

print(runtime.callcontext({kill={cpu=10000}}, coroutine.resume, co, 500))
--> =done	true	1000

-- 3000 iterations of the loop cost more than 10000 cpu: each costs 4 opcodes
-- (the comparison that jumps, two assignments, the jump back), with the
-- constants hoisted out of the loop.
print(runtime.callcontext({kill={cpu=10000}}, coroutine.resume, co, 3000))
--> =killed

-- If a coroutine ran out of resources, then it becomes dead and it cannot be resumed

print(coroutine.status(co))
--> =dead

print(coroutine.resume(co, 100))
--> =false	cannot resume dead thread

-- A coroutine started outside a context with a memory limit can end inside
-- it.  It releases its stack there, more memory than the context has used so
-- far: that used to crash the whole program.

local co = coroutine.create(function() coroutine.yield(1) end)
coroutine.resume(co)
print(runtime.callcontext({kill={memory=1000000}}, coroutine.resume, co))
--> =done	true

print(coroutine.status(co))
--> =dead

-- The same from inside a sandbox, which can't otherwise reach outside it.

print(runtime.callcontext({kill={memory=10000000, cpu=1000000}, flags="memsafe cpusafe iosafe"}, function()
    local co = coroutine.create(function() coroutine.yield(1) end)
    coroutine.resume(co)
    return runtime.callcontext({kill={memory=1000000}}, coroutine.resume, co)
end))
--> =done	done	true

-- A __close handler run by the end of a coroutine can run out of resources.
-- That ends the context, like anywhere else: it used to crash the program,
-- as the handler runs in the coroutine's goroutine.

local function closing(f)
    return setmetatable({}, {__close=f})
end

local function spin()
    while true do end
end

local function fill()
    local t = {}
    while true do t[#t + 1] = {} end
end

-- After the body yields it fails, unless the coroutine is closed.
local function suspended(handler)
    local co = coroutine.create(function()
        local x <close> = closing(function() print("not reached") end)
        local y <close> = closing(handler)
        coroutine.yield()
        error("boom")
    end)
    coroutine.resume(co)
    return co
end

for _, stop in ipairs{coroutine.close, coroutine.resume} do
    local co
    print(runtime.callcontext({kill={cpu=10000}}, function()
        co = suspended(spin)
        stop(co)
    end))
    print(coroutine.status(co))

    print(runtime.callcontext({kill={memory=100000}}, function()
        co = suspended(fill)
        stop(co)
    end))
    print(coroutine.status(co))
end
--> =killed
--> =dead
--> =killed
--> =dead
--> =killed
--> =dead
--> =killed
--> =dead

-- When it is the body that runs out of resources the handlers are not called:
-- there is nothing left to run them with.  They used to run without limits.

print(runtime.callcontext({kill={cpu=10000}}, function()
    coroutine.wrap(function()
        local x <close> = closing(function() print("not reached") end)
        spin()
    end)()
end))
--> =killed
