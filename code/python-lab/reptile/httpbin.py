import requests
from bs4 import BeautifulSoup

# 1. 设置目标URL和请求头（模拟浏览器，避免被简单反爬）
url = "https://httpbin.org/html"
headers = {
    "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36"
}

try:
    # 2. 发送GET请求，设置超时
    response = requests.get(url, headers=headers, timeout=10)
    response.raise_for_status()  # 如果状态码不是200，抛出异常

    # 3. 解析HTML内容
    soup = BeautifulSoup(response.text, "lxml")  # 或 "html.parser"

    # 4. 提取数据（示例：获取标题和所有段落）
    title = soup.title.string if soup.title else "无标题"
    paragraphs = soup.find_all("p")
    p_texts = [p.get_text(strip=True) for p in paragraphs]

    # 5. 输出结果
    print(f"页面标题: {title}")
    print("段落内容:")
    for idx, text in enumerate(p_texts, 1):
        print(f"  {idx}. {text[:50]}..." if len(text) > 50 else f"  {idx}. {text}")

except requests.exceptions.RequestException as e:
    print(f"网络请求出错: {e}")
except Exception as e:
    print(f"解析过程出错: {e}")