from fastapi import FastAPI
from pydantic import BaseModel
from typing import List

app = FastAPI()

class Inventory(BaseModel):
    product_id: int
    quantity: int

class ProductInfo(BaseModel):
    id: int
    name: str
    price: float
    quantity: int

inventory = [
    Inventory(product_id=1, quantity=50),
    Inventory(product_id=2, quantity=30)
]

@app.get("/inventory", response_model=List[Inventory])
def get_inventory():
    return inventory

@app.get("/inventory-with-products", response_model=List[ProductInfo])
def get_inventory_with_products():
    return [
        ProductInfo(id=1, name="Laptop", price=999.99, quantity=50),
        ProductInfo(id=2, name="Phone", price=599.99, quantity=30)
    ]

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8084)
