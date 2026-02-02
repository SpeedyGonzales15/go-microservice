wrk.method = "GET"
wrk.headers["Content-Type"] = "application/json"

request = function()
    -- Чередуем разные эндпоинты для более реалистичного теста
    local paths = {
        "/api/users",
        "/api/users/1",
        "/api/users/2"
    }
    local path = paths[math.random(#paths)]
    return wrk.format(nil, path)
end

done = function(summary, latency, requests)
    io.write("------------------------------\n")
    io.write(string.format("Total Requests: %d\n", summary.requests))
    io.write(string.format("Duration: %.2f seconds\n", summary.duration))
    io.write(string.format("Requests/sec: %.2f\n", summary.requests / summary.duration))
    io.write(string.format("Transfer/sec: %.2f MB\n", summary.bytes / summary.duration / 1024 / 1024))
    io.write("\nLatency Percentiles:\n")
    io.write(string.format("  50%%: %.2f ms\n", latency:percentile(50) / 1000))
    io.write(string.format("  75%%: %.2f ms\n", latency:percentile(75) / 1000))
    io.write(string.format("  90%%: %.2f ms\n", latency:percentile(90) / 1000))
    io.write(string.format("  99%%: %.2f ms\n", latency:percentile(99) / 1000))
    io.write(string.format("  Max: %.2f ms\n", latency.max / 1000))
end