do
    local function test(...)
        print(pcall(collectgarbage, ...))
    end

    test()
    --> =true

    test("collect")
    --> =true

    test("step")
    --> =true	true

    test("isrunning")
    --> =true	true

    test("stop")
    --> =true

    test("isrunning")
    --> =true	false

    test("restart")
    --> =true

    test("isrunning")
    --> =true	true

    test("setpause")
    --> =true

    test("setstepmul")
    --> =true

    test("count")
    --> ~true\t

    test("blah")
    --> ~false\t.*: invalid option

    test({})
    --> ~false\t.*must be a string
end

-- nil for an optional argument is the same as leaving it out.
do
    print(pcall(collectgarbage, nil))
    --> =true

    print(collectgarbage("param", "pause", nil) == collectgarbage("param", "pause"))
    --> =true
end
