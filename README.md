# Go Mastery — Học Go từ zero tới master

Hệ thống học Go bằng tiếng Việt, xây dựng trên **toàn bộ 84 ví dụ của [Go by Example](https://gobyexample.com)**,
được sắp xếp lại thành 15 chặng từ dễ đến khó, mở rộng thêm những kiến thức mà gobyexample chưa có
(slice internals, context, concurrency patterns, testing nâng cao, reflection, performance, runtime...),
kèm **bài tập có test tự chấm** và **3 capstone project**.

```
Đọc bài  →  Chạy & sửa code  →  Làm bài tập (go test)  →  Trả lời câu hỏi tự kiểm tra  →  Tick checklist
```

## Bắt đầu nhanh

Yêu cầu: Go ≥ 1.25 (`go version`).

```bash
make list                               # xem toàn bộ bài học
make run L=01_basics/01_hello_world     # chạy 1 bài  (= go run ./lessons/01_basics/01_hello_world)
make ex  S=01_basics                    # chấm bài tập của bạn ở chặng 01
make progress                           # bảng tiến độ toàn bộ chặng
```

## Cấu trúc repo

| Thư mục | Nội dung |
|---|---|
| [`lessons/`](lessons) | 15 chặng, mỗi bài là 1 chương trình `main.go` chạy được, comment tiếng Việt giải thích *tại sao*, `// Output:` ghi sẵn kết quả, `// GOTCHA:` / `// TIP:` cho bẫy và best practice |
| `lessons/NN_*/README.md` | Tóm tắt lý thuyết của chặng, gotchas, câu hỏi tự kiểm tra (đáp án ẩn), checklist |
| [`exercises/`](exercises) | Bài tập từng chặng: sửa `exercises.go`, chấm bằng `go test`. Lời giải ở `solution.go` (build tag `solution`) |
| [`projects/`](projects) | Capstone: CLI xử lý file song song, REST API, concurrent crawler |
| [`docs/CHEATSHEET.md`](docs/CHEATSHEET.md) | Cheat sheet toàn bộ cú pháp & idiom Go |
| [`docs/INTERVIEW.md`](docs/INTERVIEW.md) | Câu hỏi phỏng vấn Go junior → senior |
| [`docs/CONVENTIONS.md`](docs/CONVENTIONS.md) | Quy ước viết bài/bài tập (khi bạn muốn tự thêm bài) |
| [`cheat-sheet/golang_refcard.pdf`](cheat-sheet/golang_refcard.pdf) | Refcard gốc |

## Lộ trình 15 chặng

<!-- ROADMAP:START -->

| Chặng | Số bài | Bài tập |
|---|---|---|
| [Chặng 01 — Nền tảng (Basics)](lessons/01_basics) | 8 | [exercises/01_basics](exercises/01_basics) |
| [Chặng 02 — Collections (Array, Slice, Map, String)](lessons/02_collections) | 5 | [exercises/02_collections](exercises/02_collections) |
| [Chặng 03 — Functions (Hàm, Closure, Đệ quy, Higher-order)](lessons/03_functions) | 6 | [exercises/03_functions](exercises/03_functions) |
| [Chặng 04 — Types: pointer, struct, method, interface](lessons/04_types) | 7 | [exercises/04_types](exercises/04_types) |
| [Chặng 05 — Generics & Iterators](lessons/05_generics_iterators) | 3 | [exercises/05_generics_iterators](exercises/05_generics_iterators) |
| [Chặng 06 — Errors, defer, panic, recover](lessons/06_errors) | 6 | [exercises/06_errors](exercises/06_errors) |
| [Chặng 07 — Concurrency cơ bản](lessons/07_concurrency_basics) | 13 | [exercises/07_concurrency_basics](exercises/07_concurrency_basics) |
| [Chặng 08 — Concurrency Patterns](lessons/08_concurrency_patterns) | 10 | [exercises/08_concurrency_patterns](exercises/08_concurrency_patterns) |
| [Chặng 09 — Xử lý văn bản (Text Processing)](lessons/09_text_processing) | 9 | [exercises/09_text_processing](exercises/09_text_processing) |
| [Chặng 10 — Tiện ích thư viện chuẩn (Stdlib Utilities)](lessons/10_stdlib_utilities) | 8 | [exercises/10_stdlib_utilities](exercises/10_stdlib_utilities) |
| [Chặng 11 — Files & I/O](lessons/11_files_io) | 9 | [exercises/11_files_io](exercises/11_files_io) |
| [Chặng 12 — CLI & OS](lessons/12_cli_os) | 9 | [exercises/12_cli_os](exercises/12_cli_os) |
| [Chặng 13 — Networking (net/http)](lessons/13_networking) | 5 | [exercises/13_networking](exercises/13_networking) |
| [Chặng 14 — Testing](lessons/14_testing) | 3 | [exercises/14_testing](exercises/14_testing) |
| [Chặng 15 — Mastery: vượt ra ngoài cú pháp](lessons/15_mastery) | 6 | [exercises/15_mastery](exercises/15_mastery) |

<details><summary><b>Chặng 01 — Nền tảng (Basics)</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 01.01 — Hello World](lessons/01_basics/01_hello_world) | [gobyexample/hello-world](https://gobyexample.com/hello-world) |
| [Bài 01.02 — Values (giá trị và kiểu cơ bản)](lessons/01_basics/02_values) | [gobyexample/values](https://gobyexample.com/values) |
| [Bài 01.03 — Variables (biến)](lessons/01_basics/03_variables) | [gobyexample/variables](https://gobyexample.com/variables) |
| [Bài 01.04 — Constants (hằng số)](lessons/01_basics/04_constants) | [gobyexample/constants](https://gobyexample.com/constants) |
| [Bài 01.05 — For (vòng lặp)](lessons/01_basics/05_for) | [gobyexample/for](https://gobyexample.com/for) |
| [Bài 01.06 — If/Else](lessons/01_basics/06_if_else) | [gobyexample/if-else](https://gobyexample.com/if-else) |
| [Bài 01.07 — Switch](lessons/01_basics/07_switch) | [gobyexample/switch](https://gobyexample.com/switch) |
| [Bài 01.08 — Type conversion (chuyển kiểu)](lessons/01_basics/08_type_conversion) | bổ sung |

</details>

<details><summary><b>Chặng 02 — Collections (Array, Slice, Map, String)</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 02.01 — Arrays (mảng)](lessons/02_collections/01_arrays) | [gobyexample/arrays](https://gobyexample.com/arrays) |
| [Bài 02.02 — Slices (lát cắt)](lessons/02_collections/02_slices) | [gobyexample/slices](https://gobyexample.com/slices) |
| [Bài 02.03 — Maps (bảng băm)](lessons/02_collections/03_maps) | [gobyexample/maps](https://gobyexample.com/maps) |
| [Bài 02.04 — Range over built-in types](lessons/02_collections/04_range_over_built_in_types) | [gobyexample/range-over-built-in-types](https://gobyexample.com/range-over-built-in-types) |
| [Bài 02.05 — Strings and Runes](lessons/02_collections/05_strings_and_runes) | [gobyexample/strings-and-runes](https://gobyexample.com/strings-and-runes) |

</details>

<details><summary><b>Chặng 03 — Functions (Hàm, Closure, Đệ quy, Higher-order)</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 03.01 — Functions (hàm)](lessons/03_functions/01_functions) | [gobyexample/functions](https://gobyexample.com/functions) |
| [Bài 03.02 — Multiple return values (nhiều giá trị trả về)](lessons/03_functions/02_multiple_return_values) | [gobyexample/multiple-return-values](https://gobyexample.com/multiple-return-values) |
| [Bài 03.03 — Variadic functions (hàm nhiều tham số)](lessons/03_functions/03_variadic_functions) | [gobyexample/variadic-functions](https://gobyexample.com/variadic-functions) |
| [Bài 03.04 — Closures](lessons/03_functions/04_closures) | [gobyexample/closures](https://gobyexample.com/closures) |
| [Bài 03.05 — Recursion (đệ quy)](lessons/03_functions/05_recursion) | [gobyexample/recursion](https://gobyexample.com/recursion) |
| [Bài 03.06 — Function types & higher-order functions](lessons/03_functions/06_function_types_and_higher_order) | bổ sung |

</details>

<details><summary><b>Chặng 04 — Types: pointer, struct, method, interface</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 04.01 — Pointers (con trỏ)](lessons/04_types/01_pointers) | [gobyexample/pointers](https://gobyexample.com/pointers) |
| [Bài 04.02 — Structs](lessons/04_types/02_structs) | [gobyexample/structs](https://gobyexample.com/structs) |
| [Bài 04.03 — Methods (phương thức)](lessons/04_types/03_methods) | [gobyexample/methods](https://gobyexample.com/methods) |
| [Bài 04.04 — Interfaces](lessons/04_types/04_interfaces) | [gobyexample/interfaces](https://gobyexample.com/interfaces) |
| [Bài 04.05 — Type assertions, type switches & interface embedding](lessons/04_types/05_type_assertions_and_switches) | bổ sung |
| [Bài 04.06 — Enums (kiểu liệt kê)](lessons/04_types/06_enums) | [gobyexample/enums](https://gobyexample.com/enums) |
| [Bài 04.07 — Struct embedding (nhúng struct)](lessons/04_types/07_struct_embedding) | [gobyexample/struct-embedding](https://gobyexample.com/struct-embedding) |

</details>

<details><summary><b>Chặng 05 — Generics & Iterators</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 05.01 — Generics (kiểu tham số)](lessons/05_generics_iterators/01_generics) | [gobyexample/generics](https://gobyexample.com/generics) |
| [Bài 05.02 — Generic constraints (ràng buộc kiểu)](lessons/05_generics_iterators/02_generic_constraints) | bổ sung |
| [Bài 05.03 — Range over iterators (Go 1.23+)](lessons/05_generics_iterators/03_range_over_iterators) | [gobyexample/range-over-iterators](https://gobyexample.com/range-over-iterators) |

</details>

<details><summary><b>Chặng 06 — Errors, defer, panic, recover</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 06.01 — Errors](lessons/06_errors/01_errors) | [gobyexample/errors](https://gobyexample.com/errors) |
| [Bài 06.02 — Custom errors (kiểu lỗi tuỳ biến)](lessons/06_errors/02_custom_errors) | [gobyexample/custom-errors](https://gobyexample.com/custom-errors) |
| [Bài 06.03 — Defer](lessons/06_errors/03_defer) | [gobyexample/defer](https://gobyexample.com/defer) |
| [Bài 06.04 — Panic](lessons/06_errors/04_panic) | [gobyexample/panic](https://gobyexample.com/panic) |
| [Bài 06.05 — Recover](lessons/06_errors/05_recover) | [gobyexample/recover](https://gobyexample.com/recover) |
| [Bài 06.06 — Error handling patterns (mẫu xử lý lỗi thực tế)](lessons/06_errors/06_error_handling_patterns) | bổ sung |

</details>

<details><summary><b>Chặng 07 — Concurrency cơ bản</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 07.01 — Goroutines](lessons/07_concurrency_basics/01_goroutines) | [gobyexample/goroutines](https://gobyexample.com/goroutines) |
| [Bài 07.02 — Channels](lessons/07_concurrency_basics/02_channels) | [gobyexample/channels](https://gobyexample.com/channels) |
| [Bài 07.03 — Channel Buffering](lessons/07_concurrency_basics/03_channel_buffering) | [gobyexample/channel-buffering](https://gobyexample.com/channel-buffering) |
| [Bài 07.04 — Channel Synchronization](lessons/07_concurrency_basics/04_channel_synchronization) | [gobyexample/channel-synchronization](https://gobyexample.com/channel-synchronization) |
| [Bài 07.05 — Channel Directions](lessons/07_concurrency_basics/05_channel_directions) | [gobyexample/channel-directions](https://gobyexample.com/channel-directions) |
| [Bài 07.06 — Select](lessons/07_concurrency_basics/06_select) | [gobyexample/select](https://gobyexample.com/select) |
| [Bài 07.07 — Timeouts](lessons/07_concurrency_basics/07_timeouts) | [gobyexample/timeouts](https://gobyexample.com/timeouts) |
| [Bài 07.08 — Non-Blocking Channel Operations](lessons/07_concurrency_basics/08_non_blocking_channel_operations) | [gobyexample/non-blocking-channel-operations](https://gobyexample.com/non-blocking-channel-operations) |
| [Bài 07.09 — Closing Channels](lessons/07_concurrency_basics/09_closing_channels) | [gobyexample/closing-channels](https://gobyexample.com/closing-channels) |
| [Bài 07.10 — Range over Channels](lessons/07_concurrency_basics/10_range_over_channels) | [gobyexample/range-over-channels](https://gobyexample.com/range-over-channels) |
| [Bài 07.11 — Timers](lessons/07_concurrency_basics/11_timers) | [gobyexample/timers](https://gobyexample.com/timers) |
| [Bài 07.12 — Tickers](lessons/07_concurrency_basics/12_tickers) | [gobyexample/tickers](https://gobyexample.com/tickers) |
| [Bài 07.13 — Goroutine leaks và Data race](lessons/07_concurrency_basics/13_goroutine_leaks_and_race) | bổ sung |

</details>

<details><summary><b>Chặng 08 — Concurrency Patterns</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 08.01 — Worker Pools](lessons/08_concurrency_patterns/01_worker_pools) | [gobyexample/worker-pools](https://gobyexample.com/worker-pools) |
| [Bài 08.02 — WaitGroups](lessons/08_concurrency_patterns/02_waitgroups) | [gobyexample/waitgroups](https://gobyexample.com/waitgroups) |
| [Bài 08.03 — Rate Limiting](lessons/08_concurrency_patterns/03_rate_limiting) | [gobyexample/rate-limiting](https://gobyexample.com/rate-limiting) |
| [Bài 08.04 — Atomic Counters](lessons/08_concurrency_patterns/04_atomic_counters) | [gobyexample/atomic-counters](https://gobyexample.com/atomic-counters) |
| [Bài 08.05 — Mutexes](lessons/08_concurrency_patterns/05_mutexes) | [gobyexample/mutexes](https://gobyexample.com/mutexes) |
| [Bài 08.06 — Stateful Goroutines](lessons/08_concurrency_patterns/06_stateful_goroutines) | [gobyexample/stateful-goroutines](https://gobyexample.com/stateful-goroutines) |
| [Bài 08.07 — Context: hủy, timeout, deadline và giá trị theo request](lessons/08_concurrency_patterns/07_context) | bổ sung |
| [Bài 08.08 — Pipelines, Fan-out, Fan-in](lessons/08_concurrency_patterns/08_pipelines_fan_out_fan_in) | bổ sung |
| [Bài 08.09 — Các primitive khác của package sync](lessons/08_concurrency_patterns/09_sync_primitives) | bổ sung |
| [Bài 08.10 — Errgroup và Semaphore (tự cài bằng stdlib)](lessons/08_concurrency_patterns/10_errgroup_and_semaphore) | bổ sung |

</details>

<details><summary><b>Chặng 09 — Xử lý văn bản (Text Processing)</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 09.01 — Package fmt (in ấn, định dạng, đọc dữ liệu)](lessons/09_text_processing/01_fmt_package) | [gobyexample/string-formatting](https://gobyexample.com/string-formatting) |
| [Bài 09.02 — Định dạng chuỗi nâng cao (verbs, width, flags, Stringer, Formatter)](lessons/09_text_processing/02_string_formatting) | [gobyexample/string-formatting](https://gobyexample.com/string-formatting) |
| [Bài 09.03 — Các hàm xử lý chuỗi (package strings)](lessons/09_text_processing/03_string_functions) | [gobyexample/string-functions](https://gobyexample.com/string-functions) |
| [Bài 09.04 — Sắp xếp (slices.Sort và package sort)](lessons/09_text_processing/04_sorting) | [gobyexample/sorting](https://gobyexample.com/sorting) |
| [Bài 09.05 — Sắp xếp theo hàm so sánh (slices.SortFunc, cmp.Compare, cmp.Or)](lessons/09_text_processing/05_sorting_by_functions) | [gobyexample/sorting-by-functions](https://gobyexample.com/sorting-by-functions) |
| [Bài 09.06 — Text templates (text/template và html/template)](lessons/09_text_processing/06_text_templates) | [gobyexample/text-templates](https://gobyexample.com/text-templates) |
| [Bài 09.07 — Biểu thức chính quy (regexp)](lessons/09_text_processing/07_regular_expressions) | [gobyexample/regular-expressions](https://gobyexample.com/regular-expressions) |
| [Bài 09.08 — JSON (encoding/json)](lessons/09_text_processing/08_json) | [gobyexample/json](https://gobyexample.com/json) |
| [Bài 09.09 — XML (encoding/xml)](lessons/09_text_processing/09_xml) | [gobyexample/xml](https://gobyexample.com/xml) |

</details>

<details><summary><b>Chặng 10 — Tiện ích thư viện chuẩn (Stdlib Utilities)</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 10.01 — Thời gian (time.Time, time.Duration, Location)](lessons/10_stdlib_utilities/01_time) | [gobyexample/time](https://gobyexample.com/time) |
| [Bài 10.02 — Unix epoch (giây/mili/micro/nano giây kể từ 1970-01-01 UTC)](lessons/10_stdlib_utilities/02_epoch) | [gobyexample/epoch](https://gobyexample.com/epoch) |
| [Bài 10.03 — Định dạng & phân tích thời gian (Format / Parse)](lessons/10_stdlib_utilities/03_time_formatting_parsing) | [gobyexample/time-formatting-parsing](https://gobyexample.com/time-formatting-parsing) |
| [Bài 10.04 — Số ngẫu nhiên (math/rand/v2 và crypto/rand)](lessons/10_stdlib_utilities/04_random_numbers) | [gobyexample/random-numbers](https://gobyexample.com/random-numbers) |
| [Bài 10.05 — Phân tích số từ chuỗi (strconv)](lessons/10_stdlib_utilities/05_number_parsing) | [gobyexample/number-parsing](https://gobyexample.com/number-parsing) |
| [Bài 10.06 — Phân tích URL (net/url)](lessons/10_stdlib_utilities/06_url_parsing) | [gobyexample/url-parsing](https://gobyexample.com/url-parsing) |
| [Bài 10.07 — Hàm băm SHA-256, HMAC và so sánh constant-time](lessons/10_stdlib_utilities/07_sha256_hashes) | [gobyexample/sha256-hashes](https://gobyexample.com/sha256-hashes) |
| [Bài 10.08 — Mã hoá Base64 và Hex](lessons/10_stdlib_utilities/08_base64_encoding) | [gobyexample/base64-encoding](https://gobyexample.com/base64-encoding) |

</details>

<details><summary><b>Chặng 11 — Files & I/O</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 11.01 — io.Reader & io.Writer](lessons/11_files_io/01_io_reader_writer) | bổ sung |
| [Bài 11.02 — Reading Files (đọc file)](lessons/11_files_io/02_reading_files) | [gobyexample/reading-files](https://gobyexample.com/reading-files) |
| [Bài 11.03 — Writing Files (ghi file)](lessons/11_files_io/03_writing_files) | [gobyexample/writing-files](https://gobyexample.com/writing-files) |
| [Bài 11.04 — Line Filters (bộ lọc dòng)](lessons/11_files_io/04_line_filters) | [gobyexample/line-filters](https://gobyexample.com/line-filters) |
| [Bài 11.05 — File Paths (đường dẫn file)](lessons/11_files_io/05_file_paths) | [gobyexample/file-paths](https://gobyexample.com/file-paths) |
| [Bài 11.06 — Directories (thư mục)](lessons/11_files_io/06_directories) | [gobyexample/directories](https://gobyexample.com/directories) |
| [Bài 11.07 — Temporary Files and Directories (file & thư mục tạm)](lessons/11_files_io/07_temporary_files_and_directories) | [gobyexample/temporary-files-and-directories](https://gobyexample.com/temporary-files-and-directories) |
| [Bài 11.08 — Embed Directive (//go:embed)](lessons/11_files_io/08_embed_directive) | [gobyexample/embed-directive](https://gobyexample.com/embed-directive) |
| [Bài 11.09 — io/fs: trừu tượng hoá hệ thống file](lessons/11_files_io/09_fs_abstraction) | bổ sung |

</details>

<details><summary><b>Chặng 12 — CLI & OS</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 12.01 — Command-Line Arguments (tham số dòng lệnh)](lessons/12_cli_os/01_command_line_arguments) | [gobyexample/command-line-arguments](https://gobyexample.com/command-line-arguments) |
| [Bài 12.02 — Command-Line Flags (cờ dòng lệnh)](lessons/12_cli_os/02_command_line_flags) | [gobyexample/command-line-flags](https://gobyexample.com/command-line-flags) |
| [Bài 12.03 — Command-Line Subcommands (lệnh con)](lessons/12_cli_os/03_command_line_subcommands) | [gobyexample/command-line-subcommands](https://gobyexample.com/command-line-subcommands) |
| [Bài 12.04 — Environment Variables (biến môi trường)](lessons/12_cli_os/04_environment_variables) | [gobyexample/environment-variables](https://gobyexample.com/environment-variables) |
| [Bài 12.05 — Logging (log & log/slog)](lessons/12_cli_os/05_logging) | [gobyexample/logging](https://gobyexample.com/logging) |
| [Bài 12.06 — Spawning Processes (chạy tiến trình con)](lessons/12_cli_os/06_spawning_processes) | [gobyexample/spawning-processes](https://gobyexample.com/spawning-processes) |
| [Bài 12.07 — Exec'ing Processes (thay thế tiến trình hiện tại)](lessons/12_cli_os/07_execing_processes) | [gobyexample/execing-processes](https://gobyexample.com/execing-processes) |
| [Bài 12.08 — Signals (tín hiệu hệ điều hành)](lessons/12_cli_os/08_signals) | [gobyexample/signals](https://gobyexample.com/signals) |
| [Bài 12.09 — Exit (thoát chương trình với mã trạng thái)](lessons/12_cli_os/09_exit) | [gobyexample/exit](https://gobyexample.com/exit) |

</details>

<details><summary><b>Chặng 13 — Networking (net/http)</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 13.01 — HTTP Client](lessons/13_networking/01_http_client) | [gobyexample/http-client](https://gobyexample.com/http-client) |
| [Bài 13.02 — HTTP Server](lessons/13_networking/02_http_server) | [gobyexample/http-server](https://gobyexample.com/http-server) |
| [Bài 13.03 — Context trong HTTP](lessons/13_networking/03_http_context) | [gobyexample/context](https://gobyexample.com/context) |
| [Bài 13.04 — REST API với net/http (Go 1.22+)](lessons/13_networking/04_rest_api) | bổ sung |
| [Bài 13.05 — Middleware & cấu hình http.Server cho production](lessons/13_networking/05_middleware_and_server_config) | bổ sung |

</details>

<details><summary><b>Chặng 14 — Testing</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 14.01 — Testing & Benchmarking](lessons/14_testing/01_testing_and_benchmarking) | [gobyexample/testing-and-benchmarking](https://gobyexample.com/testing-and-benchmarking) |
| [Bài 14.02 — Kỹ thuật test nâng cao](lessons/14_testing/02_advanced_testing) | bổ sung |
| [Bài 14.03 — Mocking bằng interface (không cần framework)](lessons/14_testing/03_mocking_with_interfaces) | bổ sung |

</details>

<details><summary><b>Chặng 15 — Mastery: vượt ra ngoài cú pháp</b></summary>

| Bài | Nguồn |
|---|---|
| [Bài 15.01 — Packages & Modules](lessons/15_mastery/01_packages_and_modules) | bổ sung |
| [Bài 15.02 — Reflection](lessons/15_mastery/02_reflection) | bổ sung |
| [Bài 15.03 — Memory & Performance](lessons/15_mastery/03_memory_and_performance) | bổ sung |
| [Bài 15.04 — Go Idioms & Design](lessons/15_mastery/04_go_idioms_and_design) | bổ sung |
| [Bài 15.05 — Runtime & Scheduler](lessons/15_mastery/05_runtime_and_scheduler) | bổ sung |
| [Bài 15.06 — unsafe & cgo (tổng quan)](lessons/15_mastery/06_unsafe_and_cgo_overview) | bổ sung |

</details>

Capstone: [projects/](projects) — wordfreq CLI · todo REST API · concurrent crawler.

<!-- ROADMAP:END -->

## Phương pháp học hiệu quả nhất

1. **Đọc README chặng trước** (5 phút) để có bản đồ tư duy, rồi mới vào từng bài.
2. **Chạy bài, rồi phá nó.** Mỗi bài có khối `BÀI TẬP NHỎ` ở cuối — sửa code, đoán output *trước* khi chạy.
   Đoán sai chính là lúc bạn học được nhiều nhất.
3. **Gõ lại, đừng copy.** Với các bài cốt lõi (slices, interfaces, errors, channels, context), tự gõ lại từ đầu không nhìn.
4. **Làm bài tập ngay sau chặng** (`make ex S=...`). Chỉ mở `solution.go` khi đã PASS hoặc bí > 30 phút;
   sau khi xem lời giải, xoá code và tự viết lại.
5. **Trả lời câu hỏi tự kiểm tra** ở cuối README chặng *thành tiếng* trước khi mở đáp án.
6. **Ôn ngắt quãng:** đầu mỗi buổi, lướt `GOTCHA` của chặng trước: `grep -rn "GOTCHA" lessons/07_concurrency_basics`.
7. **Luôn bật race detector** với code concurrency: `go run -race`, `go test -race`.
8. **Đọc tài liệu gốc** bằng `go doc`: `go doc strings.Cut`, `go doc -all sync.WaitGroup`.

## Lịch học đề xuất

| Tuần | Chặng | Trọng tâm |
|---|---|---|
| 1 | 01 → 03 | Cú pháp, slices/maps, hàm & closure |
| 2 | 04 → 06 | Struct, method, interface, generics, iterators, error handling |
| 3 | 07 → 08 | Concurrency: goroutine, channel, select, sync, context, patterns |
| 4 | 09 → 11 | Stdlib: text, JSON, time, I/O, file |
| 5 | 12 → 14 | CLI, logging, HTTP client/server, testing |
| 6 | 15 + projects | Packages/modules, reflection, performance, runtime, 3 capstone |

Học nhanh (đã biết ngôn ngữ khác): 2–3 tuần, lướt chặng 01–03, dành thời gian cho 04, 06, 07, 08, 14.

## Editor (VS Code / gopls)

`solution.go` dùng build tag `solution` nên gopls báo *"No packages found"* khi mở file này — đó là chủ đích
(để lời giải không "lộ" vào autocomplete khi bạn làm bài). Muốn xem lời giải có highlight đầy đủ,
tạm thêm vào `settings.json`: `"gopls": { "buildFlags": ["-tags=solution"] }` rồi xoá đi khi làm bài tiếp.

## Scripts

| Lệnh | Tác dụng |
|---|---|
| `./scripts/progress.sh` (`make progress`) | Bảng tiến độ bài tập mỗi chặng |
| `./scripts/verify.sh` (`make verify`) | gofmt + vet + chạy mọi bài + test lời giải & projects với `-race` |
| `./scripts/gen_roadmap.sh` | Sinh lại bảng lộ trình trong README từ header các bài, kiểm tra phủ đủ 84 ví dụ gobyexample |

## Kiểm tra toàn repo

```bash
make verify     # gofmt + go vet + chạy mọi bài + test lời giải mẫu & projects với -race
```

> Lưu ý: `go test ./...` ở root sẽ FAIL vì bài tập của bạn chưa làm — đó là chủ đích.
> Dùng `make ex S=<chặng>` để chấm từng chặng.

## Bản quyền

Nội dung dựa trên [Go by Example](https://gobyexample.com) của Mark McGranaghan,
cấp phép [CC BY 3.0](http://creativecommons.org/licenses/by/3.0/). Phần dịch, mở rộng, bài tập và project là bổ sung của repo này.
