import { Injectable, NotFoundException, Inject } from '@nestjs/common';
import { PrismaClient } from '@prisma/client';
import { CACHE_MANAGER } from '@nestjs/cache-manager';
import type { Cache } from 'cache-manager';

const prisma = new PrismaClient();
const keyOf = (id: string) => `product:${id}`;

@Injectable()
export class ProductsService {
  constructor(@Inject(CACHE_MANAGER) private cache: Cache) {}

  async create(data: { name: string; price: number; qty: number }) {
    const created = await prisma.product.create({ data });
    return created;
  }

  async findOne(id: string) {
    const cached = await this.cache.get(keyOf(id));
    if (cached) return { ...(cached as any), cache: true };

    const product = await prisma.product.findUnique({ where: { id } });
    if (!product) throw new NotFoundException('Product not found');

    await this.cache.set(keyOf(id), product, 300_000); // 5 menit
    return { ...product, cache: false };
  }
}
