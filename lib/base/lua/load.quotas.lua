-- load tests
do
    -- If passed a function load consumes cpu and memory to build the string

    print(runtime.callcontext({kill={memory=10000}}, load, function() return "print('hello')\n" end))
    --> =killed

    print(runtime.callcontext({kill={cpu=10000}}, load, function() return "print('hello')\n" end))
    --> =killed

    -- Same if passed a big string

    print(runtime.callcontext({kill={memory=10000}}, load, ("print('hello')"):rep(1000, "\n")))
    --> =killed

    print(runtime.callcontext({kill={cpu=10000}}, load, ("print('hello')"):rep(10000, "\n")))
    --> =killed
end

-- loadfile tests
do
    -- loadfile consumes cpu and memory to load the string

    local ctx, m = runtime.callcontext({kill={memory=100000}}, loadfile, "lua/big.lua.notest")
    print(ctx, m())
    --> =done	hello

    print(runtime.callcontext({kill={memory=10000}}, loadfile, "lua/big.lua.notest"))
    --> =killed

    local ctx, m = runtime.callcontext({kill={cpu=10000}}, loadfile, "lua/big.lua.notest")
    print(ctx, m())
    --> =done	hello

    print(runtime.callcontext({kill={cpu=1000}}, loadfile, "lua/big.lua.notest"))
    --> =killed
end

-- dofile tests
do
    -- dofile consumes cpu and memory to load the string

    local ctx, m = runtime.callcontext({kill={memory=100000}}, dofile, "lua/big.lua.notest")
    print(ctx, m)
    --> =done	hello

    print(runtime.callcontext({kill={memory=10000}}, dofile, "lua/big.lua.notest"))
    --> =killed

    local ctx, m = runtime.callcontext({kill={cpu=10000}}, dofile, "lua/big.lua.notest")
    print(ctx, m)
    --> =done	hello

    print(runtime.callcontext({kill={cpu=1000}}, dofile, "lua/big.lua.notest"))
    --> =killed
end

-- A binary chunk is refused in a context that requires any compliance flag, as
-- any hard limit does.  Text is not.
do
    local dumped = string.dump(function() return "ran" end)
    local function try(def, ...)
        return select(2, runtime.callcontext(def, function(...)
            local f, err = load(...)
            return f and f() or err
        end, ...))
    end
    for _, flag in ipairs{"cpusafe", "memsafe", "timesafe", "iosafe"} do
        print(flag, try({flags=flag}, dumped))
    end
    --> =cpusafe	attempt to load a binary chunk in a restricted context
    --> =memsafe	attempt to load a binary chunk in a restricted context
    --> =timesafe	attempt to load a binary chunk in a restricted context
    --> =iosafe	attempt to load a binary chunk in a restricted context
    print(try({kill={cpu=10000}}, dumped, "x", "b"))
    --> =attempt to load a binary chunk in a restricted context
    print(try({kill={memory=1000000}}, dumped, "x", "b"))
    --> =attempt to load a binary chunk in a restricted context
    print(try({kill={cpu=10000}}, "return 'text'"))
    --> =text

    -- Nor in a context made inside a restricted one.
    print(select(2, runtime.callcontext({kill={cpu=10000}}, function()
        return try({}, dumped)
    end)))
    --> =attempt to load a binary chunk in a restricted context

    -- The chunk can come from a function, or from a file.
    print(try({flags="cpusafe"}, coroutine.wrap(function() coroutine.yield(dumped) end)))
    --> =attempt to load a binary chunk in a restricted context
    local name = os.tmpname()
    local f = io.open(name, "wb")
    f:write(dumped)
    f:close()
    print(select(2, runtime.callcontext({kill={cpu=10000}}, loadfile, name)))
    --> =nil	attempt to load a binary chunk in a restricted context
    print(select(2, runtime.callcontext({kill={cpu=10000}}, pcall, dofile, name)))
    --> ~^false\t.*attempt to load a binary chunk in a restricted context
    os.remove(name)

    -- A context with no hard limit and no flag is not restricted.
    print(try({}, dumped))
    --> =ran
    print(try({stop={cpu=10000}}, dumped))
    --> =ran
end
