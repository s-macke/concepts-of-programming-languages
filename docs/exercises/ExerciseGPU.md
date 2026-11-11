# Exercise - GPU Programming with Shadertoy

If you do not finish during the lecture period, please finish it as homework.

All tasks run in the browser on <https://www.shadertoy.com>. You don't need to install anything, and you can run shaders without an account. You need an account only to save them, so copy your code into a local file from time to time.

If Shadertoy is not reachable, use the editor of [The Book of Shaders](https://thebookofshaders.com) or [GLSL Sandbox](https://glslsandbox.com) instead.

## Explore

- Click through some shaders on Shadertoy, e.g. the most popular ones. Open the code of at least two of them.
- Pick one shader and explain to your neighbor what it does. Which part of the code is responsible for which part of the image?
- Look at the FPS counter below the image. Which shaders are fast, which ones are slow? Can you guess why?

## Task 1 - Prime numbers

In the lecture, we tested prime numbers on the CPU and the GPU. Now you do the same in Shadertoy: every pixel stands for one number and shows whether this number is prime.

### Step 0

Create a new shader (<https://www.shadertoy.com/new>). Show a horizontal gradient:

```glsl
void mainImage(out vec4 fragColor, in vec2 fragCoord) {
    fragColor = vec4(vec3(fragCoord.x / iResolution.x), 1.0);
}
```

Before you run it: What will the image look like?

### From 2D to 1D

Shadertoy is a 2D Parallel For. Every pixel gets its coordinate `(x, y)`. But for the prime numbers you need **one** number per pixel.

Number the pixels row by row, like the elements of an array:

```glsl
ivec2 p = ivec2(fragCoord);                  // pixel coordinate as whole numbers
int index = p.y * int(iResolution.x) + p.x;  // 1D index: row * width + column
```

- `fragCoord` contains the center of the pixel, e.g. `(0.5, 0.5)`. `ivec2(...)` cuts off the `.5` and gives whole numbers.
- Every row has `iResolution.x` pixels. So row `y` starts at index `y * width`.
- Check your index: Divide it by the number of pixels and show it as a color, like in Step 0. What do you expect to see if your index is correct?

### The prime test

- Write a function `bool isPrime(int n)`. Test the divisors only up to √n, otherwise the following steps will freeze your browser.
- Show prime numbers white and all other numbers black.
- Look at the image. Do you see a pattern?

### Make the GPU sweat

The FPS counter shows at most 60 FPS, the refresh rate of your display. You only see a difference when one frame takes longer than 1/60 second. With small numbers, the GPU is simply too fast.

- Test the **same** large prime number in every pixel, like in the lecture: `1073741827`. What happens to the FPS?
- Now take a prime number twice as large: `2147483647` = 2³¹ − 1. This is the largest prime number that fits into a 32-bit `int`, and at the same time the largest `int` at all. Before you run it: How will the FPS change? Remember, you only test up to √n.
- Does your shader still run? If the browser freezes or the image stays black, see "Overflow" below.
- Now test different numbers again, but close to the maximum: `n = 2147483647 - index`. About one in 21 of these numbers is prime. Compare the FPS with the previous step. Why is it so different? (Hint: the lecture, "95 % small, 5 % large")

### Overflow

`int` in GLSL has 32 bits. The usual loop condition `d * d <= n` breaks for numbers close to 2³¹:

- For `n = 2147483647`, the loop reaches `d = 46341`. Then `d * d = 2147488281`, which does not fit into an `int`.
- The result overflows and becomes negative. A negative number is `<= n`, so the loop does not stop.
- Worse: there is no `int` larger than 2147483647. So `d * d <= n` is *always* true. The loop runs about 2 billion times, until `d == n`, and then reports "not prime".
- Write the condition without a multiplication: `d <= n / d`

On the GPU, you have no exceptions and no debugger. An overflow shows up only as a wrong image or a frozen browser.

## Task 2 - Mandelbrot

The Mandelbrot set is computed with a loop for every pixel. Start with `z = 0` and repeat

    z = z² + c

where `c` is the coordinate of the pixel as a complex number. If `|z|` grows larger than 2, the point is not in the set. Stop after a maximum number of iterations, e.g. 200.

Hint: A complex number fits into a `vec2`. The square of `(x, y)` is `(x² − y², 2xy)`.

- Before you run it: Predict which areas of the image need many iterations and which areas need only a few.
- Show the number of iterations as a color. This is a map of how much work every pixel does.
- Animate it with `iTime`, e.g. zoom into the image.
- Which areas are expensive, and why?

## Common mistakes

- `float f = 1;` does not compile. GLSL has no implicit conversion from `int` to `float`. Write `1.0` or `float(i)`.
- `fragCoord` contains the center of the pixel: `(0.5, 0.5)`, `(1.5, 0.5)`, ... Use `int(fragCoord.x)` or `ivec2(fragCoord)` if you need whole numbers.
- The origin `(0, 0)` is at the **bottom left**, not at the top left.
- Recursion is not allowed in GLSL.
- `int` has 32 bits and overflows silently: `d * d <= n` breaks for large `n`. Use `d <= n / d`.

## If you finish early

- Make something nice: a plasma effect with `sin()` of the coordinates and `iTime`, or animated shapes with distance functions (see the circle from the lecture).
- [compute.toys](https://compute.toys): Shadertoy for compute shaders (WebGPU). Try the prime numbers as a real compute shader. Needs a browser with WebGPU support.
- [GPU-Puzzles](https://github.com/srush/GPU-Puzzles): Learn the CUDA programming model with small puzzles in Python (Google Colab).

## After this Exercise

- You can write simple shaders in GLSL
- You understand the GPU as a Parallel For, where you only write the body
- You can explain why loops with different lengths are expensive on the GPU
