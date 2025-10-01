import { Module } from '@nestjs/common';
import { CacheModule } from '@nestjs/cache-manager';
import * as redisStore from 'cache-manager-ioredis-yet';
import { ProductsModule } from './products/products.module';

@Module({
  imports: [
    CacheModule.register({
      isGlobal: true,
      store: redisStore as any,
      url: process.env.REDIS_URL,
      ttl: 300, // detik
    }),
    ProductsModule,
  ],
})
export class AppModule {}