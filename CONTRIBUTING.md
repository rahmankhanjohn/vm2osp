# Contributing to vm2osp

Thank you for considering contributing to vm2osp! This document outlines how you can help make vm2osp better.

## How to Contribute

### 1. Fork the Repository

Fork the [vm2osp repository](https://github.com/rahmankhanjohn/vm2osp) to your GitHub account.

### 2. Clone Your Fork

```bash
git clone https://github.com/YOUR_USERNAME/vm2osp.git
cd vm2osp
```

### 3. Create a Branch

```bash
git checkout -b feature/your-feature-name
```

### 4. Make Your Changes

Make your changes and commit them:

```bash
git add .
git commit -s -m "feat: add your feature description"
```

Note: All commits must be signed off with `Signed-off-by: Your Name <your.email@example.com>`. You can use `git commit -s` to do this automatically.

### 5. Push to Your Fork

```bash
git push origin feature/your-feature-name
```

### 6. Create a Pull Request

Go to your fork on GitHub and click "New Pull Request". Describe your changes and submit the PR.

## Areas We Need Help With

We welcome contributions in these areas:

- **Disk conversion**: Implement actual qemu-img conversion (currently stubbed)
- **Driver injection**: Virtio driver injection for Windows images
- **Network injection**: Network configuration injection into disk images
- **Web UI**: Build a web interface for managing migrations
- **Kubernetes operator**: Build a k0rdent operator for automated migration
- **Prometheus metrics**: Add metrics endpoint for monitoring
- **Testing**: Add unit and integration tests
- **Documentation**: Improve documentation and examples

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`)
- Write tests for new functionality
- Update documentation when changing behavior
- Keep commits atomic and focused

## Code of Conduct

Please be respectful and inclusive in all interactions. We follow the [CNCF Code of Conduct](https://github.com/cncf/foundation/blob/main/code-of-conduct.md).

## License

By contributing to vm2osp, you agree that your contributions will be licensed under the MIT License.
