# Support complex dtypes (complex64/complex128) on CPU, matching NumPy

(Issue viết local, không đăng lên GitHub. Repo tắt Issues; ý tưởng có nhắc ở Discussion #11971 "FFT in tinygrad": "complex numbers were not supported", không maintainer nào bác.)

Người dùng muốn làm FFT/xử lý tín hiệu/mô phỏng lượng tử bằng tinygrad trên CPU, cần tensor số phức. Hiện tại (đã chạy frontend bằng `uv run` trên host): `Tensor([1+2j])` → `RuntimeError: Could not infer dtype of (1+2j)`; `Tensor(np.array([1+2j], 'complex64'))` → `KeyError: 'complex64'` (`dtype.py:312-314`). `dtype.py:185` ghi `# we don't support complex type`.

```python
a = Tensor([1+2j, 3-4j]); b = Tensor(np.array([2j, 1e20+1e20j], np.complex64))
(a / b).numpy()          # mong đợi == np.complex64 a / b của NumPy (hữu hạn)
(a * 1j).dtype           # mong đợi dtypes.complex64
abs(Tensor([3e30+4e30j])).numpy()   # mong đợi float32 5e30
```

Mong đợi: complex64/complex128 đúng như NumPy ở tạo/xuất dữ liệu, số học, hàm (abs, exp, sqrt), reduce, matmul, cast, gập hằng, mọi kích thước tensor; promotion theo lattice của tinygrad.
