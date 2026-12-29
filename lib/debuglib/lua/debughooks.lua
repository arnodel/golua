local function hook() end

do
    debug.sethook(hook, "clr", 10)
    print(debug.gethook())
    --> ~function.*\tcrl\t10

    debug.sethook()
    print(debug.gethook())
    --> =nil		0
end

do
    local co = coroutine.create(function() end)
    debug.sethook(co, hook, "cr", -8)
    print(debug.gethook(co))
    --> ~function.*\tcr\t0

    debug.sethook(co)
    print(debug.gethook(co))
    --> =nil		0
end

-- Errors
do
    local co = coroutine.create(function() end)

    print(pcall(debug.gethook, false))
    --> ~false\t.*#1 must be a thread

    print(pcall(debug.sethook, 123))
    --> ~false\t.*2 arguments needed

    print(pcall(debug.sethook, co, hook))
    --> ~false\t.*3 arguments needed

    print(pcall(debug.sethook, co, hook, {}))
    --> ~false\t.*#3 must be a string

    print(pcall(debug.sethook, hook, "cr", "hello"))
    --> ~false\t.*#3 must be an integer

end

-- nil for an optional argument is the same as leaving it out.
do
    local function hook() end
    debug.sethook(hook, "r", nil)
    print(debug.gethook(nil) == hook)
    --> =true

    -- Without a hook function, the hook is reset whatever the mask.
    debug.sethook(nil, "l")
    print((debug.gethook()))
    --> =nil

    local co = coroutine.create(hook)
    debug.sethook(co, hook, "r")
    debug.sethook(co, nil)
    print((debug.gethook(co)))
    --> =nil

    print(pcall(debug.sethook, hook, nil))
    --> ~^false\t.*#2 must be a string
end
